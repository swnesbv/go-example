// Package router собирает HTTP-маршруты приложения.
// Обработчики бизнес-логики остаются в своих пакетах; здесь описывается
// только сопоставление URL с обработчиками.
package router

import (
	"log"
	"net/http"
	"path"
	"strings"
)

// New создаёт и возвращает HTTP-маршрутизатор приложения.
func New() http.Handler {
	mux := http.NewServeMux()

	registerProfileRoutes(mux)
	registerArticleRoutes(mux)
	registerPlanningRoutes(mux)
	registerChatRoutes(mux)
	registerSubscriptionRoutes(mux)
	registerSliderRoutes(mux)

	// Статика обслуживается отдельным префиксом. Каталог sfl/static
	// должен содержать только общедоступные ресурсы.
	mux.Handle("/static/", staticHandler())

	// Middleware для восстановления после паники и логирования.
	return recoverMiddleware(mux)
}

// recoverMiddleware перехватывает паники, логирует их и возвращает 500.
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// staticHandler раздаёт ./sfl/static БЕЗ листинга каталогов.
func staticHandler() http.Handler {
	fs := http.FileServer(http.Dir("./sfl/static"))
	return http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Иначе FileServer показывает список файлов каталога
		// (утечка имён загрузок и email в путях /static/img/art/<email>/).
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		// SVG может содержать скрипты: при прямом переходе отдаём как вложение,
		// чтобы не получить stored XSS в origin сайта. В <img> работает как раньше.
		if strings.EqualFold(path.Ext(r.URL.Path), ".svg") {
			w.Header().Set("Content-Disposition", "attachment")
		}
		fs.ServeHTTP(w, r)
	}))
}