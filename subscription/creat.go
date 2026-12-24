package subscription

import (
	"context"
	"net/http"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

func ToUpUsSsc(w http.ResponseWriter, r *http.Request) {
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
	i, err := userIdSsc(w, pg.Pool, id)
	if err != nil {
		return
	}
	// Одобрять может только адресат подписки.
	if i.To_user == nil || *i.To_user != cls.User_id {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/ssc/update_ssc.html", "./tpl/base.html")
	case http.MethodPost:
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		// Проверка прав и в SQL — на случай гонки/подмены id.
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE subscription SET completed=$2, updated_at=now() WHERE id=$1 AND to_user=$3",
			id, flag, cls.User_id)
		if err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-touser-ssc", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func ToUpGroupSsc(w http.ResponseWriter, r *http.Request) {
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
	i, err := roomIdSsc(w, pg.Pool, id, cls.User_id)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/ssc/update_ssc.html", "./tpl/base.html")
	case http.MethodPost:
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE subscription SET completed=$2, updated_at=now() WHERE id=$1 AND to_group IN (SELECT id FROM groups WHERE owner=$3)",
			id, flag, cls.User_id)
		if err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-to-room-ssc", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}