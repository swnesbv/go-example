package search

import (
    "net/http"

    "github.com/jackc/pgx/v5"

    "m/article"
)

func searcArt(w http.ResponseWriter, rows pgx.Rows) ([]*article.Article, error) {
    defer rows.Close()
    var list []*article.Article
    for rows.Next() {
        i := new(article.Article)
        if err := rows.Scan(&i.Id, &i.Title, &i.Completed); err != nil {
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