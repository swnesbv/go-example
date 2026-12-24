package sqlcsv

import (
	"context"
	"encoding/csv"
	"log"
	"net/http"
	"strings"
	"time"

	"m/authtoken"
	"m/connect"
	"m/render"
)

// ImpArt — экспорт статей пользователя в CSV.
// Было: файл в публичной статике + заголовок в конце файла (буфер csv.Writer
// сбрасывался после прямой записи строк). Теперь — поток в ответ, всё через Converter.
func ImpArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qCsvRows(w, pg.Pool, "article", cls.User_id)
	if err != nil {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="article.csv"`)
	conv := NewConverter(rows)
	conv.TimeFormat = time.RFC3339
	if err := conv.Write(w); err != nil {
		// Заголовки уже отправлены — только логируем.
		log.Printf("sqlcsv: ImpArt write: %v", err)
	}
}

// ExpArt — импорт статей из CSV.
func ExpArt(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/csv/export.html", "./tpl/base.html")
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "file required", http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()

		reader := csv.NewReader(file)
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			http.Error(w, "bad csv: "+err.Error(), http.StatusBadRequest)
			return
		}

		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		ctx := context.Background()
		tx, err := pg.Pool.Begin(ctx)
		if err != nil {
			http.Error(w, "tx error", http.StatusInternalServerError)
			return
		}
		// Rollback после успешного Commit возвращает pgx.ErrTxClosed — это штатно.
		defer func() { _ = tx.Rollback(ctx) }()

		for n, row := range rows {
			if n == 0 && len(row) > 0 && row[0] == "id" {
				continue // строка заголовка больше не импортируется как статья
			}
			if len(row) < 3 {
				http.Error(w, "csv: ожидается минимум 3 колонки (id,title,description)", http.StatusBadRequest)
				return
			}
			title := strings.TrimSpace(row[1])
			if title == "" {
				continue
			}
			_, err := tx.Exec(ctx,
				"INSERT INTO article (title,description,img,owner,completed,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,now(),$6)",
				title, row[2], nil, cls.User_id, false, nil)
			if err != nil {
				http.Error(w, "insert error: "+err.Error(), http.StatusBadRequest)
				return
			}
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "commit error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/author-id-article", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}