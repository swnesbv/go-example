package booking

import (
    "context"
    "encoding/base64"
    "encoding/json"
    "net/http"
    "strings"
    "time"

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
        render.Page(w, nil, "./tpl/navbar.html", "./tpl/booking/creat.html", "./tpl/base.html")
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
            "INSERT INTO booking (title, description, owner, created_at) VALUES ($1,$2,$3,now())",
            title, description, cls.User_id)
        if err != nil {
            http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
            return
        }
        http.Redirect(w, r, "/all-bkg", http.StatusSeeOther)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

func setPeriodCookie(w http.ResponseWriter, path string, data authtoken.ListData) error {
    list, err := json.Marshal(data)
    if err != nil {
        return err
    }
    http.SetCookie(w, &http.Cookie{
        Name:     "Period",
        Value:    base64.StdEncoding.EncodeToString(list),
        Path:     path,
        MaxAge:   3600,
        HttpOnly: true,
        SameSite: http.SameSiteLaxMode,
        // Secure: true — включить при работе по HTTPS.
    })
    return nil
}

func Period(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        render.Page(w, nil, "./tpl/navbar.html", "./tpl/booking/period.html", "./tpl/base.html")
    case http.MethodPost:
        // Каждая ошибка проверяется отдельно (раньше первая затиралась второй).
        start, err := time.Parse(time.DateOnly, r.FormValue("start"))
        if err != nil {
            http.Error(w, "bad start date", http.StatusBadRequest)
            return
        }
        end, err := time.Parse(time.DateOnly, r.FormValue("end"))
        if err != nil {
            http.Error(w, "bad end date", http.StatusBadRequest)
            return
        }
        if start.After(end) {
            http.Error(w, "start must be <= end", http.StatusBadRequest)
            return
        }
        if err := setPeriodCookie(w, "/search-period-days", authtoken.ListData{D_start: start, D_end: end}); err != nil {
            http.Error(w, "cookie error", http.StatusInternalServerError)
            return
        }
        http.Redirect(w, r, "/search-period-days", http.StatusSeeOther)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

func PeriodHours(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        render.Page(w, nil, "./tpl/navbar.html", "./tpl/booking/period_hours.html", "./tpl/base.html")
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
        // Время без даты (для сравнения с массивом hours).
        ss, _ := time.Parse(time.TimeOnly, start.Format(time.TimeOnly))
        ee, _ := time.Parse(time.TimeOnly, end.Format(time.TimeOnly))
        data := authtoken.ListData{D_start: start, D_end: end, Start: ss, End: ee}
        if err := setPeriodCookie(w, "/search-period-hours", data); err != nil {
            http.Error(w, "cookie error", http.StatusInternalServerError)
            return
        }
        http.Redirect(w, r, "/search-period-hours", http.StatusSeeOther)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

func UpBkg(w http.ResponseWriter, r *http.Request) {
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
    i, err := idBkg(w, pg.Pool, id, cls)
    if err != nil {
        return
    }

    switch r.Method {
    case http.MethodGet:
        render.Page(w, i, "./tpl/navbar.html", "./tpl/booking/update.html", "./tpl/base.html")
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
        _, err = pg.Pool.Exec(context.Background(),
            "UPDATE booking SET title=$3, description=$4, completed=$5, updated_at=now() WHERE id=$1 AND owner=$2",
            id, cls.User_id, title, description, flag)
        if err != nil {
            http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
            return
        }
        http.Redirect(w, r, "/all-bkg", http.StatusSeeOther)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}