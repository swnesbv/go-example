package search

import (
    "net/http"

    "m/connect"
    "m/render"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    pg, e := connect.ConnSql()
    if e != nil {
        http.Error(w, "db unavailable", http.StatusInternalServerError)
        return
    }
    rows, err := qSearchArt(w, r, pg.Pool)
    if err != nil {
        return
    }
    list, err := searcArt(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/art/search.html", "./tpl/base.html")
}