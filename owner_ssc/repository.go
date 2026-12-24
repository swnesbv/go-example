package owner_ssc

import (
    "context"
    "net/http"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

func qsOwSsc(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(), "SELECT * FROM subscription WHERE owner=$1", owner)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}