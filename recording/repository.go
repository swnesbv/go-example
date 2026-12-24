package recording

import (
    "context"
    "net/http"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

const schCols = "id,title,description,owner,st_hour,en_hour," +
    "COALESCE(hours,'{}'),COALESCE(occupied,'{}'),completed,created_at,updated_at"

// FIX(G): occupied хранит «время суток» (год 0), поэтому сравниваем по ::time,
// а не полными датами — иначе фильтр всегда пустой.
func qSearch(w http.ResponseWriter, conn *pgxpool.Pool, start, end time.Time) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT "+schCols+" FROM schedule "+
            "WHERE st_hour <= $1 AND en_hour >= $2 "+
            "AND (occupied IS NULL OR NOT EXISTS ("+
            "SELECT 1 FROM unnest(occupied) AS o WHERE o::time >= $1::time AND o::time <= $2::time))",
        start, end)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qRcgAll(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT id,owner,to_schedule,record_d,record_h,completed,created_at,updated_at FROM recording")
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}