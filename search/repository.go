package search

import (
    "context"
    "net/http"
    "strings"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

// escapeLike экранирует %, _ и \ — иначе пользователь управляет шаблоном LIKE.
func escapeLike(s string) string {
    s = strings.ReplaceAll(s, `\`, `\\`)
    s = strings.ReplaceAll(s, `%`, `\%`)
    s = strings.ReplaceAll(s, `_`, `\_`)
    return s
}

func qSearchArt(w http.ResponseWriter, r *http.Request, conn *pgxpool.Pool) (pgx.Rows, error) {
    q := escapeLike(r.URL.Query().Get("q"))
    // LOWER($2): раньше нижний регистр применялся только к title — поиск не находил "Go" по "go".
    rows, err := conn.Query(context.Background(),
        "SELECT id,title,completed FROM article WHERE completed=$1 AND LOWER(title) LIKE '%' || LOWER($2) || '%'",
        true, q)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}