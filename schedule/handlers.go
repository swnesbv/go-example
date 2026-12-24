package schedule

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"m/authtoken"
	"m/connect"
	"m/render"
)

func SchSelect(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := qSchSelect(w, pg.Pool)
		if err != nil {
			return
		}
		list, err := allSelect(w, rows)
		if err != nil {
			return
		}
		render.Page(w, list, "./tpl/navbar.html", "./tpl/schedule/select.html", "./tpl/base.html")

	case http.MethodPost:
		id, err := strconv.Atoi(r.FormValue("to_schedule"))
		if err != nil || id < 1 {
			http.Error(w, "bad to_schedule", http.StatusBadRequest)
			return
		}
		date, err := time.Parse(time.DateTime, r.FormValue("date"))
		if err != nil {
			http.Error(w, "bad date", http.StatusBadRequest)
			return
		}
		hour, err := time.Parse(time.TimeOnly, r.FormValue("hour"))
		if err != nil {
			http.Error(w, "bad hour", http.StatusBadRequest)
			return
		}

		ctx := context.Background()
		tx, err := pg.Pool.Begin(ctx)
		if err != nil {
			http.Error(w, "tx error", http.StatusInternalServerError)
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		// FIX(B): COALESCE — первая запись не падает на NULL occupied.
		var hours, occupied []time.Time
		err = tx.QueryRow(ctx, "SELECT COALESCE(hours,'{}'), COALESCE(occupied,'{}') FROM schedule WHERE id=$1 FOR UPDATE", id).
			Scan(&hours, &occupied)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "schedule not found", http.StatusNotFound)
			} else {
				http.Error(w, "db query error", http.StatusInternalServerError)
			}
			return
		}
		free := false
		for _, h := range hours {
			if h.Equal(hour) {
				free = true
				break
			}
		}
		for _, o := range occupied {
			if o.Equal(hour) {
				free = false
				break
			}
		}
		if !free {
			http.Error(w, "это время уже занято", http.StatusConflict)
			return
		}

		if _, err := tx.Exec(ctx,
			"INSERT INTO recording (owner,to_schedule,record_d,record_h,created_at) VALUES ($1,$2,$3,$4,now())",
			cls.User_id, id, date, hour); err != nil {
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx,
			"UPDATE schedule SET occupied=array_cat(occupied,$2), completed=$3, updated_at=now() WHERE id=$1",
			id, []time.Time{hour}, false); err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "commit error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-recording", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func SchAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qSch(w, pg.Pool)
	if err != nil {
		return
	}
	list, err := allSch(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/schedule/all.html", "./tpl/base.html")
}