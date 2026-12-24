package recording

import (
    "net/http"
    "time"

    "github.com/jackc/pgx/v5"

    "m/options"
)

func rcgSearch(w http.ResponseWriter, rows pgx.Rows) ([]*Schedule, error) {
    defer rows.Close()
    var list []*Schedule
    for rows.Next() {
        i := new(Schedule)
        var hh, oo []time.Time
        if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.St_hour, &i.En_hour, &hh, &oo,
            &i.Completed, &i.Created_at, &i.Updated_at); err != nil {
            http.Error(w, "scan error", http.StatusInternalServerError)
            return nil, err
        }
        i.Hours = options.FmtHours(hh)
        i.Occupied = options.FmtHours(oo)
        list = append(list, i)
    }
    if err := rows.Err(); err != nil {
        http.Error(w, "rows error", http.StatusInternalServerError)
        return nil, err
    }
    return list, nil
}

func allRcg(w http.ResponseWriter, rows pgx.Rows) ([]*Recording, error) {
    defer rows.Close()
    var list []*Recording
    for rows.Next() {
        i := new(Recording)
        if err := rows.Scan(&i.Id, &i.Owner, &i.To_schedule, &i.Record_d, &i.Record_h,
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