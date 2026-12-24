package recording

import (
    "net/http"

    "m/authtoken"
    "m/connect"
    "m/render"
)

func Search(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    i, err := authtoken.TokenSearch(w, r)
    if i == nil || err != nil {
        return
    }
    pg, e := connect.ConnSql()
    if e != nil {
        http.Error(w, "db unavailable", http.StatusInternalServerError)
        return
    }
    rows, err := qSearch(w, pg.Pool, i.D_start, i.D_end)
    if err != nil {
        return
    }
    list, err := rcgSearch(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/recording/search.html", "./tpl/base.html")
}

func RcgAll(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    pg, e := connect.ConnSql()
    if e != nil {
        http.Error(w, "db unavailable", http.StatusInternalServerError)
        return
    }
    rows, err := qRcgAll(w, pg.Pool)
    if err != nil {
        return
    }
    list, err := allRcg(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/recording/all.html", "./tpl/base.html")
}