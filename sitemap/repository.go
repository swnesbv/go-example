package sitemap

import (
    "context"
    "net/http"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

func qSpArt(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT id, title, description, img, owner, completed, created_at, updated_at FROM article WHERE completed=$1", true)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}