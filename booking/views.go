package booking

import (
    "context"
    "errors"
    "net/http"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "m/authtoken"
    "m/options"
)

// FIX(D): массивы сканируем в []time.Time и форматируем в Go.
func allSearchD(w http.ResponseWriter, rows pgx.Rows) ([]*Provision_d, error) {
    defer rows.Close()
    var list []*Provision_d
    for rows.Next() {
        i := new(Provision_d)
        var sd, ed, dd []time.Time
        if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.St_date, &i.En_date, &sd, &ed, &dd,
            &i.Completed, &i.Created_at, &i.Updated_at); err != nil {
            http.Error(w, "scan error", http.StatusInternalServerError)
            return nil, err
        }
        i.S_dates, i.E_dates, i.Dates = options.FmtDates(sd), options.FmtDates(ed), options.FmtDates(dd)
        list = append(list, i)
    }
    if err := rows.Err(); err != nil {
        http.Error(w, "rows error", http.StatusInternalServerError)
        return nil, err
    }
    return list, nil
}

func allSearcH(w http.ResponseWriter, rows pgx.Rows) ([]*Provision_h, error) {
    defer rows.Close()
    var list []*Provision_h
    for rows.Next() {
        i := new(Provision_h)
        var sh, eh, hh []time.Time
        if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.St_hour, &i.En_hour, &sh, &eh, &hh,
            &i.Completed, &i.Created_at, &i.Updated_at); err != nil {
            http.Error(w, "scan error", http.StatusInternalServerError)
            return nil, err
        }
        i.S_hours, i.E_hours, i.Hours = options.FmtTimes(sh), options.FmtTimes(eh), options.FmtHours(hh)
        list = append(list, i)
    }
    if err := rows.Err(); err != nil {
        http.Error(w, "rows error", http.StatusInternalServerError)
        return nil, err
    }
    return list, nil
}

func allBkg(w http.ResponseWriter, rows pgx.Rows) ([]*Booking, error) {
    defer rows.Close()
    var list []*Booking
    for rows.Next() {
        i := new(Booking)
        if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.To_prv_d, &i.To_prv_h, &i.St_date, &i.En_date, &i.St_hour, &i.En_hour,
            &i.Completed, &i.Created_at, &i.Updated_at); err != nil {
            http.Error(w, "scan error", http.StatusInternalServerError)
            return nil, err
        }
        list = append(list, i)
    }
    if err := rows.Err(); err != nil {
        http.Error(w, "rows error", http.StatusInternalServerError)
        return nil, err
    }
    return list, nil
}

func idBkg(w http.ResponseWriter, conn *pgxpool.Pool, id int, cls *authtoken.Claims) (Booking, error) {
    var i Booking
    err := conn.QueryRow(context.Background(),
        "SELECT id,title,description,owner,to_prv_d,to_prv_h,st_date,en_date,st_hour,en_hour,completed,created_at,updated_at FROM booking WHERE id=$1 AND owner=$2",
        id, cls.User_id).
        Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.To_prv_d, &i.To_prv_h, &i.St_date, &i.En_date, &i.St_hour, &i.En_hour,
            &i.Completed, &i.Created_at, &i.Updated_at)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "booking not found", http.StatusNotFound)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
    }
    return i, err
}