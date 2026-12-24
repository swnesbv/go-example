package sqlcsv

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RowsToMaps(rows pgx.Rows) ([]map[string]any, error) {
	defer rows.Close()
	fds := rows.FieldDescriptions()
	result := make([]map[string]any, 0)
	for rows.Next() {
		v, err := rows.Values()
		if err != nil {
			return nil, err
		}
		row := make(map[string]any, len(fds))
		for i, fd := range fds {
			row[string(fd.Name)] = v[i]
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func ColumnNames(rows pgx.Rows) []string {
	fds := rows.FieldDescriptions()
	names := make([]string, len(fds))
	for i, fd := range fds {
		names[i] = fd.Name
	}
	return names
}

func qCsvRows(w http.ResponseWriter, conn *pgxpool.Pool, table string, owner int) (pgx.Rows, error) {
	// Identifier.Sanitize защищает от SQL-инъекции через имя таблицы.
	sqlstr := "SELECT * FROM " + pgx.Identifier{table}.Sanitize() + " WHERE owner=$1"
	rows, err := conn.Query(context.Background(), sqlstr, owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}


/*func qCsvArtColumns(w http.ResponseWriter, rows pgx.Rows) (list []*article.Article, err error) {

    defer rows.Close()
	for rows.Next() {
		i := new(article.Article)
		err = rows.Scan(
			&i.Id,
			&i.Title,
			&i.Description,
			&i.Img,
			&i.Owner,
			&i.Completed,
			&i.Created_at,
			&i.Updated_at,
		)
		if err != nil {
			fmt.Fprintf(w, " Error Scan..! : %+v\n", err)
			return
		}
		list = append(list, i)
	}
	return list, err
}*/