package provision

import (
	"context"
	"net/http"
	"strings"
	"time"

	"m/authtoken"
	"m/connect"
	"m/render"
)

func CreatDays(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/provision/creat.html", "./tpl/base.html")
	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		start, terr := time.Parse(time.DateOnly, r.FormValue("start"))
		if terr != nil {
			http.Error(w, "bad start date", http.StatusBadRequest)
			return
		}
		end, terr := time.Parse(time.DateOnly, r.FormValue("end"))
		if terr != nil {
			http.Error(w, "bad end date", http.StatusBadRequest)
			return
		}
		if start.After(end) {
			http.Error(w, "start must be <= end", http.StatusBadRequest)
			return
		}
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"INSERT INTO provision_d (title,description,owner,st_date,en_date,created_at) VALUES ($1,$2,$3,$4,$5,now())",
			title, description, cls.User_id, start, end)
		if err != nil {
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-prv-days", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func CreatHours(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/provision/creat_hours.html", "./tpl/base.html")
	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		start, terr := time.ParseInLocation("2006-01-02T15:04:05", r.FormValue("start")+":00", time.UTC)
		if terr != nil {
			http.Error(w, "bad start datetime", http.StatusBadRequest)
			return
		}
		end, terr := time.ParseInLocation("2006-01-02T15:04:05", r.FormValue("end")+":00", time.UTC)
		if terr != nil {
			http.Error(w, "bad end datetime", http.StatusBadRequest)
			return
		}
		if !start.Before(end) {
			http.Error(w, "start must be < end", http.StatusBadRequest)
			return
		}
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"INSERT INTO provision_h (title,description,owner,st_hour,en_hour,created_at) VALUES ($1,$2,$3,$4,$5,now())",
			title, description, cls.User_id, start, end)
		if err != nil {
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-prv-hours", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}