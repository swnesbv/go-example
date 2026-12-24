package schedule

import (
	"context"
	"net/http"
	"strings"
	"time"

	"m/authtoken"
	"m/connect"
	"m/render"
)

func Creat(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/schedule/creat.html", "./tpl/base.html")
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
		list, terr := psForm(w, r)
		if terr != nil {
			return
		}
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"INSERT INTO schedule (title,description,owner,st_hour,en_hour,hours,created_at) VALUES ($1,$2,$3,$4,$5,$6,now())",
			title, description, cls.User_id, start, end, list)
		if err != nil {
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-schedule", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}