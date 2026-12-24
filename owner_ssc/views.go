package owner_ssc

import (
    "context"
    "net/http"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

func owSsc(w http.ResponseWriter, rows pgx.Rows) ([]*Subscription, error) {
    defer rows.Close()
    var list []*Subscription
    for rows.Next() {
        i := new(Subscription)
        if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.To_user, &i.To_group, &i.Completed, &i.Created_at, &i.Updated_at); err != nil {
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

func ownerIdSsc(w http.ResponseWriter, conn *pgxpool.Pool, id, owner int) (Subscription, error) {
    var i Subscription
    err := conn.QueryRow(context.Background(),
        "SELECT * FROM subscription WHERE id=$1 AND owner=$2", id, owner).
        Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
            &i.To_user, &i.To_group, &i.Completed, &i.Created_at, &i.Updated_at)
    if err != nil {
        http.Error(w, "subscription not found", http.StatusNotFound)
    }
    return i, err
}