package chat

import (
	"context"
	"net/http"
	"strings"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

func Creat(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/chat/creativity.html", "./tpl/base.html")
	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"INSERT INTO groups (title, description, owner, created_at) VALUES ($1,$2,$3,now())",
			title, description, cls.User_id)
		if err != nil {
			http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-group", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpGr(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	group, err := idGroup(w, pg.Pool, id)
	if err != nil {
		return
	}
	// Обновлять может только владелец группы.
	if group.Owner != cls.User_id {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, group, "./tpl/navbar.html", "./tpl/chat/update.html", "./tpl/base.html")
	case http.MethodPost:
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		// Повторный connect.ConnSql удалён — пул уже получен выше.
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE groups SET title=$3, description=$4, completed=$5, updated_at=now() WHERE id=$1 AND owner=$2",
			id, cls.User_id, title, description, flag)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-or-owner-group", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}