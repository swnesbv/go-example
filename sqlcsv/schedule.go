package sqlcsv

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

var hourRe = regexp.MustCompile(`\d{2}:\d{2}:\d{2}`)

func normHours(list []string) string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		if m := hourRe.FindString(v); m != "" {
			out = append(out, m)
		}
	}
	return strings.Join(out, "|")
}

func parseHours(v string) []time.Time {
	list := make([]time.Time, 0)
	for _, p := range strings.Split(v, "|") {
		m := hourRe.FindString(p)
		if m == "" {
			continue
		}
		if t, err := time.Parse(time.TimeOnly, m); err == nil {
			list = append(list, t)
		}
	}
	return list
}

func parseTS(v string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, time.DateTime, "2006-01-02 15:04:05 -0700 MST"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("bad timestamp %q", v)
}

const schCols = "id,title,description,owner,st_hour,en_hour," +
	"COALESCE(hours,'{}'),COALESCE(occupied,'{}'),completed,created_at,updated_at"

// ImpSch — экспорт расписаний в CSV.
// FIX: буферизуем целиком, проверяем Scan/rows.Err/ошибки записи.
func ImpSch(w http.ResponseWriter, r *http.Request) {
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
	rows, err := pg.Pool.Query(context.Background(), "SELECT "+schCols+" FROM schedule WHERE owner=$1", cls.User_id)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var buf bytes.Buffer
	wr := csv.NewWriter(&buf)
	_ = wr.Write([]string{"id", "title", "description", "owner", "st_hour", "en_hour", "hours", "occupied", "completed", "created_at", "updated_at"})

	for rows.Next() {
		i := new(Schedule)
		var hh, oo []time.Time
		if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
			&i.St_hour, &i.En_hour, &hh, &oo,
			&i.Completed, &i.Created_at, &i.Updated_at); err != nil {
			log.Printf("sqlcsv: ImpSch scan: %v", err)
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		i.Hours = options.FmtHours(hh)
		i.Occupied = options.FmtHours(oo)

		st, en, upd := "", "", ""
		if i.St_hour != nil {
			st = i.St_hour.Format(time.RFC3339)
		}
		if i.En_hour != nil {
			en = i.En_hour.Format(time.RFC3339)
		}
		if i.Updated_at != nil {
			upd = i.Updated_at.Format(time.RFC3339)
		}
		if err := wr.Write([]string{
			strconv.Itoa(i.Id), i.Title, i.Description, strconv.Itoa(i.Owner),
			st, en, normHours(i.Hours), normHours(i.Occupied),
			strconv.FormatBool(i.Completed), i.Created_at.Format(time.RFC3339), upd,
		}); err != nil {
			log.Printf("sqlcsv: ImpSch write: %v", err)
			http.Error(w, "csv write error", http.StatusInternalServerError)
			return
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("sqlcsv: ImpSch rows: %v", err)
		http.Error(w, "rows error", http.StatusInternalServerError)
		return
	}
	wr.Flush()
	if err := wr.Error(); err != nil {
		http.Error(w, "csv flush error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="schedule.csv"`)
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("sqlcsv: ImpSch response: %v", err)
	}
}

// ExpSch — импорт расписаний из CSV.
func ExpSch(w http.ResponseWriter, r *http.Request) {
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
		defer func() { _ = tx.Rollback(ctx) }()

		for n, row := range rows {
			if n == 0 && len(row) > 0 && row[0] == "id" {
				continue
			}
			if len(row) < 8 {
				http.Error(w, "csv: ожидается минимум 8 колонок", http.StatusBadRequest)
				return
			}
			// FIX: пустые даты -> NULL (экспорт пишет "" для NULL).
			var sh, eh any
			if strings.TrimSpace(row[4]) != "" {
				t, err := parseTS(row[4])
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				sh = t
			}
			if strings.TrimSpace(row[5]) != "" {
				t, err := parseTS(row[5])
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				eh = t
			}
			lt := parseHours(row[6])
			lt2 := parseHours(row[7])
			_, err = tx.Exec(ctx,
				"INSERT INTO schedule (title,description,owner,st_hour,en_hour,hours,occupied,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,now(),$8)",
				row[1], row[2], cls.User_id, sh, eh, lt, lt2, nil)
			if err != nil {
				http.Error(w, "insert error: "+err.Error(), http.StatusBadRequest)
				return
			}
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "commit error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-schedule", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}