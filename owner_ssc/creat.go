package owner_ssc

import (
	"context"
	"net/http"
	"strings"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

func addSsc(w http.ResponseWriter, r *http.Request, column string) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/owner_ssc/creativity.html", "./tpl/base.html")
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
		// column — только константы "to_user"/"to_group" из вызовов ниже.
		sqlstr := "INSERT INTO subscription (title, description, owner, " + column + ", created_at) VALUES ($1,$2,$3,$4,now())"
		_, err := pg.Pool.Exec(context.Background(), sqlstr, title, description, cls.User_id, id)
		if err != nil {
			http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-ssc", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func AddSscUs(w http.ResponseWriter, r *http.Request) { addSsc(w, r, "to_user") }
func AddSscGr(w http.ResponseWriter, r *http.Request) { addSsc(w, r, "to_group") }

func OwrUpSsc(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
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
	i, err := ownerIdSsc(w, pg.Pool, id, cls.User_id)
	if err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/owner_ssc/update.html", "./tpl/base.html")
	case http.MethodPost:
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"UPDATE subscription SET title=$3, description=$4, updated_at=now() WHERE id=$1 AND owner=$2",
			id, cls.User_id, title, description)
		if err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-ssc", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func OwrDelSsc(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		data := struct{ Items string }{Items: cls.Email}
		render.Page(w, data, "./tpl/navbar.html", "./tpl/owner_ssc/delete.html", "./tpl/base.html")
	case http.MethodPost:
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"DELETE FROM subscription WHERE id=$1 AND owner=$2", id, cls.User_id)
		if err != nil {
			http.Error(w, "delete error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-ssc", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}