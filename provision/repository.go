package provision

import (
    "context"
    "net/http"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

const prvDCols = "id,title,description,owner,st_date,en_date," +
    "COALESCE(s_dates,'{}'),COALESCE(e_dates,'{}'),COALESCE(dates,'{}')," +
    "completed,created_at,updated_at"

const prvHCols = "id,title,description,owner,st_hour,en_hour," +
    "COALESCE(s_hours,'{}'),COALESCE(e_hours,'{}'),COALESCE(hours,'{}')," +
    "completed,created_at,updated_at"

func qPrvD(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(), "SELECT "+prvDCols+" FROM provision_d")
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qPrvH(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(), "SELECT "+prvHCols+" FROM provision_h")
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}