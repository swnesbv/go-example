package article

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func qArtCount(ctx context.Context, w http.ResponseWriter, conn *pgxpool.Pool) (int, error) {
	var count int
	err := conn.QueryRow(ctx, "SELECT COUNT(*) FROM article").Scan(&count)
	if err != nil {
		log.Printf("article: count: %v", err)
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return count, err
}

func qArt(ctx context.Context, w http.ResponseWriter, conn *pgxpool.Pool, limit, offset int) (pgx.Rows, error) {
	rows, err := conn.Query(ctx,
		"SELECT id, title, description, img, owner, completed, created_at, updated_at FROM article ORDER BY id LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		log.Printf("article: query: %v", err)
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qUsArt(ctx context.Context, w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(ctx, "SELECT * FROM article WHERE owner=$1", owner)
	if err != nil {
		log.Printf("article: user query: %v", err)
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

/*func qArtBool(w http.ResponseWriter, conn *pgxpool.Pool) (rows pgx.Rows, err error) {

	rows, err = conn.Query(context.Background(), "SELECT id, title, description, img, owner, completed, created_at, updated_at FROM article WHERE completed=$1", true)

	if err != nil {
		switch {
		case true:
			fmt.Fprintf(w, "Error: Query..! : %+v\n", err)
			break
		}
		return
	}
	fmt.Println(" qArt goroutine..", runtime.NumGoroutine())
	return rows,err
}
*/

