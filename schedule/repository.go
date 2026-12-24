package schedule

import (
    "context"
    "net/http"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

const schCols = "id,title,description,owner,st_hour,en_hour," +
    "COALESCE(hours,'{}'),COALESCE(occupied,'{}'),completed,created_at,updated_at"

func qSchSelect(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT "+schCols+" FROM schedule WHERE en_hour >= $1", time.Now().UTC())
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qSch(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(), "SELECT "+schCols+" FROM schedule ORDER BY id DESC")
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}