package provision

import (
    "context"
    "errors"
    "net/http"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "m/options"
)

func allPrvD(w http.ResponseWriter, rows pgx.Rows) ([]*Provision_d, error) {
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

func allPrvH(w http.ResponseWriter, rows pgx.Rows) ([]*Provision_h, error) {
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

func idPrvD(w http.ResponseWriter, conn *pgxpool.Pool, id int) (Provision_d, error) {
    var i Provision_d
    var sd, ed, dd []time.Time
    err := conn.QueryRow(context.Background(), "SELECT "+prvDCols+" FROM provision_d WHERE id=$1", id).
        Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.St_date, &i.En_date, &sd, &ed, &dd,
            &i.Completed, &i.Created_at, &i.Updated_at)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "provision not found", http.StatusNotFound)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
        return i, err
    }
    i.S_dates, i.E_dates, i.Dates = options.FmtDates(sd), options.FmtDates(ed), options.FmtDates(dd)
    return i, nil
}

func idPrvH(w http.ResponseWriter, conn *pgxpool.Pool, id int) (Provision_h, error) {
    var i Provision_h
    var sh, eh, hh []time.Time
    err := conn.QueryRow(context.Background(), "SELECT "+prvHCols+" FROM provision_h WHERE id=$1", id).
        Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.St_hour, &i.En_hour, &sh, &eh, &hh,
            &i.Completed, &i.Created_at, &i.Updated_at)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "provision not found", http.StatusNotFound)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
        return i, err
    }
    i.S_hours, i.E_hours, i.Hours = options.FmtTimes(sh), options.FmtTimes(eh), options.FmtHours(hh)
    return i, nil
}