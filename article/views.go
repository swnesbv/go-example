package article

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"m/authtoken"
)

func allArt(w http.ResponseWriter, rows pgx.Rows) ([]*Article, error) {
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

func userArt(w http.ResponseWriter, rows pgx.Rows) ([]*Article, error) {
	return allArt(w, rows)
}

func authorArt(w http.ResponseWriter, conn *pgxpool.Pool, id int, cls *authtoken.Claims) (*Article, error) {
	i := new(Article)
	err := conn.QueryRow(context.Background(),
		"SELECT id,title,description,img,owner,completed,created_at,updated_at FROM article WHERE id=$1 AND owner=$2", id, cls.User_id).
		Scan(&i.Id, &i.Title, &i.Description, &i.Img, &i.Owner,
			&i.Completed, &i.Created_at, &i.Updated_at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "not found", http.StatusNotFound)
		} else {
			http.Error(w, "db query error", http.StatusInternalServerError)
		}
		return nil, err
	}
	return i, nil
}

func idArt(w http.ResponseWriter, conn *pgxpool.Pool, id int) (Article, error) {
	var i Article
	err := conn.QueryRow(context.Background(),
		"SELECT id,title,description,img,owner,completed,created_at,updated_at FROM article WHERE id=$1", id).
		Scan(&i.Id, &i.Title, &i.Description, &i.Img, &i.Owner,
			&i.Completed, &i.Created_at, &i.Updated_at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "not found", http.StatusNotFound) // FIX: было NotFound(w, nil)
		} else {
			http.Error(w, "db query error", http.StatusInternalServerError)
		}
	}
	return i, err
}

func idSlider(conn *pgxpool.Pool, id int) (Slider, error) {
	var i Slider
	err := conn.QueryRow(context.Background(),
		"SELECT id,collection_id,title,description,owner,to_collection,to_art,to_sch,to_prv_d,to_prv_h,"+
			"COALESCE(lt_t,'{}'),COALESCE(lt_d,'{}'),COALESCE(pfile,'{}'),completed,created_at,updated_at FROM slider WHERE to_art=$1", id).
		Scan(&i.Id, &i.Collection_id, &i.Title, &i.Description, &i.Owner,
			&i.To_collection, &i.To_art, &i.To_sch, &i.To_prv_d, &i.To_prv_h,
			&i.Lt_t, &i.Lt_d, &i.Pfile, &i.Completed, &i.Created_at, &i.Updated_at)
	if errors.Is(err, pgx.ErrNoRows) {
		return Slider{}, nil
	}
	if err != nil {
		log.Printf("article: slider: %v", err)
	}
	return i, err
}

func OnAuth(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if _, err := fmt.Fprintf(w, `{"authorized":true,"user_id":%d}`, cls.User_id); err != nil {
		log.Printf("article: OnAuth write: %v", err)
	}
}