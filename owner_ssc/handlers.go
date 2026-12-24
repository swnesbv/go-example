package owner_ssc

import (
	"net/http"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

func OwrAllSsc(w http.ResponseWriter, r *http.Request) {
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
	rows, err := qsOwSsc(w, pg.Pool, cls.User_id)
	if err != nil {
		return
	}
	list, err := owSsc(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/owner_ssc/all.html", "./tpl/base.html")
}

func DetOwrSsc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	// OnToken вместо ListToken: аноним больше не проходит с owner=0.
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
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
	type ListData struct {
		Auth string
		I    Subscription
	}
	render.Page(w, ListData{Auth: cls.Email, I: i},
		"./tpl/navbar.html", "./tpl/owner_ssc/detail.html", "./tpl/base.html")
}