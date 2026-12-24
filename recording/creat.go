package recording

import (
    "encoding/base64"
    "encoding/json"
    "net/http"
    "time"

    "m/authtoken"
    "m/render"
)

func Period(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        render.Page(w, nil, "./tpl/navbar.html", "./tpl/recording/period.html", "./tpl/base.html")
    case http.MethodPost:
        start, err := time.ParseInLocation("2006-01-02T15:04:05", r.FormValue("start")+":00", time.UTC)
        if err != nil {
            http.Error(w, "bad start datetime", http.StatusBadRequest)
            return
        }
        end, err := time.ParseInLocation("2006-01-02T15:04:05", r.FormValue("end")+":00", time.UTC)
        if err != nil {
            http.Error(w, "bad end datetime", http.StatusBadRequest)
            return
        }
        if !start.Before(end) {
            http.Error(w, "start must be < end", http.StatusBadRequest)
            return
        }
        list, err := json.Marshal(authtoken.ListData{D_start: start, D_end: end})
        if err != nil {
            http.Error(w, "marshal error", http.StatusInternalServerError)
            return
        }
        http.SetCookie(w, &http.Cookie{
            Name:     "Period",
            Value:    base64.StdEncoding.EncodeToString(list),
            Path:     "/all-sch-search",
            MaxAge:   3600,
            HttpOnly: true,
            SameSite: http.SameSiteLaxMode,
        })
        http.Redirect(w, r, "/all-sch-search", http.StatusSeeOther)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}