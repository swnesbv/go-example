package booking

import (
    "net/http"

    "m/authtoken"
    "m/connect"
    "m/render"
)

func SearchDays(w http.ResponseWriter, r *http.Request) {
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
    list, err := allSearchD(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/provision/all_days.html", "./tpl/base.html")
}

func SearcHours(w http.ResponseWriter, r *http.Request) {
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
    rows, err := prvSearcHours(w, pg.Pool, i.D_start, i.D_end, i.Start, i.End)
    if err != nil {
        return
    }
    list, err := allSearcH(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/provision/all_hours.html", "./tpl/base.html")
}

func BkgAll(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    pg, e := connect.ConnSql()
    if e != nil {
        http.Error(w, "db unavailable", http.StatusInternalServerError)
        return
    }
    rows, err := qBkg(w, pg.Pool)
    if err != nil {
        return
    }
    list, err := allBkg(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/booking/all.html", "./tpl/base.html")
}