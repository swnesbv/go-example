package sitemap

import (
    "net/http"

    "github.com/jackc/pgx/v5"
)

func allSpArt(w http.ResponseWriter, rows pgx.Rows) ([]*Article, error) {
    defer rows.Close()
    var list []*Article
    for rows.Next() {
        i := new(Article)
        if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Img, &i.Owner,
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