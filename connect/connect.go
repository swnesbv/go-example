package connect

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type PgPool struct {
	Pool *pgxpool.Pool
}

var (
	PgInstance *PgPool
	pgOnce     sync.Once
	pgErr      error
)

func ConnSql() (*PgPool, error) {
	pgOnce.Do(func() {
		if err := godotenv.Load(); err != nil {
			fmt.Println("connect: .env не найден, используются переменные окружения")
		}
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			pgErr = errors.New("connect: не задана переменная окружения DATABASE_URL")
			return
		}
		cfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			pgErr = fmt.Errorf("connect: разбор DATABASE_URL: %w", err)
			return
		}
		// Дефолты применяем, только если значение не задано явно.
		if cfg.MaxConns == 0 {
			cfg.MaxConns = 10
		}
		if cfg.MinConns > cfg.MaxConns { // FIX: MinConns не может превышать MaxConns
			cfg.MinConns = cfg.MaxConns
		}
		if cfg.MaxConnLifetime == 0 {
			cfg.MaxConnLifetime = time.Hour
		}
		if cfg.MaxConnIdleTime == 0 {
			cfg.MaxConnIdleTime = 30 * time.Minute
		}
		if cfg.HealthCheckPeriod == 0 {
			cfg.HealthCheckPeriod = time.Minute
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			pgErr = fmt.Errorf("connect: создание пула: %w", err)
			return
		}
		if err := pool.Ping(ctx); err != nil {
			pool.Close()
			pgErr = fmt.Errorf("connect: проверка связи с БД: %w", err)
			return
		}
		PgInstance = &PgPool{Pool: pool}
		fmt.Println("connect: DATABASE OK")
	})
	return PgInstance, pgErr
}