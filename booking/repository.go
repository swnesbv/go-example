package booking

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

// FIX(B): явные колонки + COALESCE массивов (NULL -> '{}').
const prvDCols = "id,title,description,owner,st_date,en_date," +
    "COALESCE(s_dates,'{}'),COALESCE(e_dates,'{}'),COALESCE(dates,'{}')," +
    "completed,created_at,updated_at"

const prvHCols = "id,title,description,owner,st_hour,en_hour," +
    "COALESCE(s_hours,'{}'),COALESCE(e_hours,'{}'),COALESCE(hours,'{}')," +
    "completed,created_at,updated_at"

func qSearch(w http.ResponseWriter, conn *pgxpool.Pool, start, end time.Time) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT "+prvDCols+" FROM provision_d "+
            "WHERE st_date <= $1 AND en_date >= $2 AND (NOT daterange($1, $2, '[]') @> ANY(dates) OR dates IS NULL)",
        start, end)
    if err != nil {
        log.Printf("booking: qSearch: %v", err)
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func prvSearcHours(w http.ResponseWriter, conn *pgxpool.Pool, start, end, s, e time.Time) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT "+prvHCols+" FROM provision_h "+
            "WHERE st_hour <= $1 AND en_hour >= $2 AND (NOT tsrange($3, $4, '[]') @> ANY(hours) OR hours IS NULL)",
        start, end, s, e)
    if err != nil {
        log.Printf("booking: prvSearcHours: %v", err)
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qBkg(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT id,title,description,owner,to_prv_d,to_prv_h,st_date,en_date,st_hour,en_hour,completed,created_at,updated_at FROM booking")
    if err != nil {
        log.Printf("booking: qBkg: %v", err)
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}