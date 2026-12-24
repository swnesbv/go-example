package subscription

import (
    "net/http"

    "m/authtoken"
    "m/connect"
    "m/render"
)

func AllSsc(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    pg, e := connect.ConnSql()
    if e != nil {
        http.Error(w, "db unavailable", http.StatusInternalServerError)
        return
    }
    rows, err := qsAllSsc(w, pg.Pool)
    if err != nil {
        return
    }
    list, err := allSsc(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/ssc/all.html", "./tpl/base.html")
}

func ToUsAllSsc(w http.ResponseWriter, r *http.Request) {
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
    rows, err := qsUserAllSsc(w, pg.Pool, cls.User_id)
    if err != nil {
        return
    }
    list, err := userSsc(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/ssc/user.html", "./tpl/base.html")
}

func ToGroupAllSsc(w http.ResponseWriter, r *http.Request) {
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
    rows, err := qsGroupAllSsc(w, pg.Pool, cls.User_id)
    if err != nil {
        return
    }
    list, err := roomSsc(w, rows)
    if err != nil {
        return
    }
    render.Page(w, list, "./tpl/navbar.html", "./tpl/ssc/group.html", "./tpl/base.html")
}