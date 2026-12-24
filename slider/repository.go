package slider

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FIX(B): COALESCE текстовых массивов (text[] -> []string поддерживается pgx).
const collCols = "id,collection_id,owner,COALESCE(pfile,'{}'),completed,created_at,updated_at"
const slCols = "id,collection_id,title,description,owner,to_collection,to_art,to_sch,to_prv_d,to_prv_h," +
	"COALESCE(lt_t,'{}'),COALESCE(lt_d,'{}'),COALESCE(pfile,'{}'),completed,created_at,updated_at"

func qCollection(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT "+collCols+" FROM collection WHERE owner=$1 ORDER BY id", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qSlider(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT "+slCols+" FROM slider WHERE owner=$1 ORDER BY id", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qArt(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT id FROM article WHERE owner=$1 ORDER BY id", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qSch(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT id FROM schedule WHERE owner=$1 ORDER BY id", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qPrvD(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT id FROM provision_d WHERE owner=$1 ORDER BY id", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qPrvH(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT id FROM provision_h WHERE owner=$1 ORDER BY id", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}