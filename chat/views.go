package chat

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func idUs(w http.ResponseWriter, conn *pgxpool.Pool, list []int) ([]*ChUser, error) {
	rows, err := conn.Query(context.Background(),
		"SELECT user_id,username,email FROM users WHERE user_id = ANY($1)", list)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
		return nil, err // КРИТИЧНО: раньше return не было → rows.Close() на nil → паника
	}
	defer rows.Close()
	var names []*ChUser
	for rows.Next() {
		i := new(ChUser)
		if err := rows.Scan(&i.User_id, &i.Username, &i.Email); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return nil, err
		}
		names = append(names, i)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return nil, err
	}
	return names, nil
}

func usChat(w http.ResponseWriter, rows pgx.Rows) ([]*MsgUser, error) {
	defer rows.Close()
	var list []*MsgUser
	for rows.Next() {
		i := new(MsgUser)
		if err := rows.Scan(&i.Id, &i.Coming, &i.Img, &i.Owner, &i.To_user,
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

func scanGroups(w http.ResponseWriter, rows pgx.Rows) ([]*Group, error) {
	defer rows.Close()
	var list []*Group
	for rows.Next() {
		i := new(Group)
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

func allGroup(w http.ResponseWriter, rows pgx.Rows) ([]*Group, error) {
	return scanGroups(w, rows)
}

func userGroup(w http.ResponseWriter, rows pgx.Rows) ([]*Group, error) {
	return scanGroups(w, rows)
}

func idGroup(w http.ResponseWriter, conn *pgxpool.Pool, id int) (Group, error) {
	var i Group
	err := conn.QueryRow(context.Background(), "SELECT * FROM groups WHERE id=$1", id).
		Scan(&i.Id, &i.Title, &i.Description, &i.Img, &i.Owner,
			&i.Completed, &i.Created_at, &i.Updated_at)
	if err != nil {
		http.Error(w, "group not found", http.StatusNotFound)
	}
	return i, err
}

func groupChat(w http.ResponseWriter, rows pgx.Rows) ([]*MsgGroup, error) {
	defer rows.Close()
	var list []*MsgGroup
	for rows.Next() {
		i := new(MsgGroup)
		if err := rows.Scan(&i.Id, &i.Coming, &i.Img, &i.Owner, &i.To_group,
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