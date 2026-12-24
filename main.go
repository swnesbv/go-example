package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"m/connect"
	"m/router"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Подключаемся к БД до запуска HTTP-сервера: приложение не должно
	// принимать запросы, если обязательное хранилище недоступно.
	pg, err := connect.ConnSql()
	if err != nil {
		return fmt.Errorf("main: база данных недоступна: %w", err)
	}
	if pg != nil && pg.Pool != nil {
		defer pg.Pool.Close()
	}

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router.New(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,  // добавлено: защита от медленных клиентов
		WriteTimeout:      30 * time.Second,  // добавлено: защита от медленных клиентов
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Ошибка запуска передаётся в основной поток. log.Fatal из goroutine
	// вызывал os.Exit и обходил штатное закрытие сервера и пула БД.
	serveErr := make(chan error, 1)
	go func() {
		log.Printf("HTTP-сервер запущен: http://localhost%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	shutdownErr := srv.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = srv.Close()
	}
	log.Printf("main: завершение работы заняло %v", time.Since(start))

	select {
	case err := <-serveErr:
		if err != nil {
			return fmt.Errorf("main: ошибка HTTP-сервера: %w", err)
		}
	default:
	}
	if shutdownErr != nil {
		return fmt.Errorf("main: ошибка graceful shutdown: %w", shutdownErr)
	}

	log.Println("HTTP-сервер остановлен")
	return nil
}
