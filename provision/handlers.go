package provision

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

func PrvAllD(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qPrvD(w, pg.Pool)
	if err != nil {
		return
	}
	list, err := allPrvD(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/provision/all_days.html", "./tpl/base.html")
}

func PrvAllH(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qPrvH(w, pg.Pool)
	if err != nil {
		return
	}
	list, err := allPrvH(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/provision/all_hours.html", "./tpl/base.html")
}

func IdPrvDays(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		i, err := idPrvD(w, pg.Pool, id)
		if err != nil {
			return
		}
		render.Page(w, i, "./tpl/navbar.html", "./tpl/provision/detail_days.html", "./tpl/base.html")

	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		start, err := time.Parse(time.DateOnly, r.FormValue("start"))
		if err != nil {
			http.Error(w, "bad start date", http.StatusBadRequest)
			return
		}
		end, err := time.Parse(time.DateOnly, r.FormValue("end"))
		if err != nil {
			http.Error(w, "bad end date", http.StatusBadRequest)
			return
		}
		if start.After(end) {
			http.Error(w, "start must be <= end", http.StatusBadRequest)
			return
		}

		ctx := context.Background()
		tx, err := pg.Pool.Begin(ctx)
		if err != nil {
			http.Error(w, "tx error", http.StatusInternalServerError)
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		// FIX(B): COALESCE массивов — первая бронь больше не падает на NULL.
		var st, en *time.Time
		var sDates, eDates []time.Time
		err = tx.QueryRow(ctx,
			"SELECT st_date, en_date, COALESCE(s_dates,'{}'), COALESCE(e_dates,'{}') FROM provision_d WHERE id=$1 FOR UPDATE", id).
			Scan(&st, &en, &sDates, &eDates)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "provision not found", http.StatusNotFound)
			} else {
				http.Error(w, "db query error", http.StatusInternalServerError)
			}
			return
		}
		if (st != nil && start.Before(*st)) || (en != nil && end.After(*en)) {
			http.Error(w, "интервал вне периода provision", http.StatusBadRequest)
			return
		}
		for k := range sDates {
			if k < len(eDates) && !start.After(eDates[k]) && !end.Before(sDates[k]) {
				http.Error(w, "интервал пересекается с существующей бронью", http.StatusConflict)
				return
			}
		}

		if _, err := tx.Exec(ctx,
			"INSERT INTO booking (title,description,owner,to_prv_d,st_date,en_date,created_at) VALUES ($1,$2,$3,$4,$5,$6,now())",
			title, description, cls.User_id, id, start, end); err != nil {
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx,
			"UPDATE provision_d SET s_dates=array_cat(s_dates,$2), e_dates=array_cat(e_dates,$3), dates=array_cat(dates,$4), updated_at=now() WHERE id=$1",
			id, []time.Time{start}, []time.Time{end}, []time.Time{start, end}); err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "commit error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-bkg", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func IdPrvHours(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		i, err := idPrvH(w, pg.Pool, id)
		if err != nil {
			return
		}
		render.Page(w, i, "./tpl/navbar.html", "./tpl/provision/detail_hours.html", "./tpl/base.html")

	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		start, err := time.ParseInLocation("2006-01-02T15:04:05", r.FormValue("start")+":00", time.UTC)
		if err != nil {
			http.Error(w, "bad start datetime", http.StatusBadRequest)
			return
		}
		end, err := time.ParseInLocation("2006-01-02T15:04:05", r.FormValue("end")+":00", time.UTC)
		if err != nil {
			http.Error(w, "bad end datetime", http.StatusBadRequest)
			return
		}
		if !start.Before(end) {
			http.Error(w, "start must be < end", http.StatusBadRequest)
			return
		}
		ss, _ := time.Parse(time.TimeOnly, start.Format(time.TimeOnly))
		ee, _ := time.Parse(time.TimeOnly, end.Format(time.TimeOnly))

		ctx := context.Background()
		tx, err := pg.Pool.Begin(ctx)
		if err != nil {
			http.Error(w, "tx error", http.StatusInternalServerError)
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		var st, en *time.Time
		var sHours, eHours []time.Time
		err = tx.QueryRow(ctx,
			"SELECT st_hour, en_hour, COALESCE(s_hours,'{}'), COALESCE(e_hours,'{}') FROM provision_h WHERE id=$1 FOR UPDATE", id).
			Scan(&st, &en, &sHours, &eHours)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "provision not found", http.StatusNotFound)
			} else {
				http.Error(w, "db query error", http.StatusInternalServerError)
			}
			return
		}
		if (st != nil && start.Before(*st)) || (en != nil && end.After(*en)) {
			http.Error(w, "интервал вне периода provision", http.StatusBadRequest)
			return
		}
		for k := range sHours {
			if k < len(eHours) && start.Before(eHours[k]) && end.After(sHours[k]) {
				http.Error(w, "интервал пересекается с существующей бронью", http.StatusConflict)
				return
			}
		}

		if _, err := tx.Exec(ctx,
			"INSERT INTO booking (title,description,owner,to_prv_h,st_hour,en_hour,created_at) VALUES ($1,$2,$3,$4,$5,$6,now())",
			title, description, cls.User_id, id, start, end); err != nil {
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx,
			"UPDATE provision_h SET s_hours=array_cat(s_hours,$2), e_hours=array_cat(e_hours,$3), hours=array_cat(hours,$4), updated_at=now() WHERE id=$1",
			id, []time.Time{start}, []time.Time{end}, []time.Time{ss, ee}); err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "commit error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-bkg", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}