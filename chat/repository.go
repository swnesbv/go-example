package chat

import (
    "context"
    "errors"
    "log"
    "net/http"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

// FIX: to_user сканируем в *int (nullable); различаем 403/500.
func qSscChUs(w http.ResponseWriter, conn *pgxpool.Pool, id int) ([]int, error) {
    var owner int
    var toUser *int
    var completed bool
    err := conn.QueryRow(context.Background(),
        "SELECT owner, to_user, completed FROM subscription WHERE id=$1 AND completed=$2", id, true).
        Scan(&owner, &toUser, &completed)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "subscription not found or not approved", http.StatusForbidden)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
        return nil, err
    }
    if toUser == nil {
        http.Error(w, "not a user subscription", http.StatusBadRequest)
        return nil, errors.New("chat: subscription has no to_user")
    }
    return []int{owner, *toUser}, nil
}

// FIX: участники передаются аргументом — без повторного qSscChUs.
func qUsCh(w http.ResponseWriter, conn *pgxpool.Pool, id int, members []int) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT id,coming,img,owner,to_user,completed,created_at,updated_at FROM msguser WHERE owner = ANY($1) AND to_user=$2 AND completed=$3",
        members, id, true)
    if err != nil {
        log.Printf("chat: qUsCh: %v", err)
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qSscGrChUs(w http.ResponseWriter, conn *pgxpool.Pool, id int) ([]int, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT owner FROM subscription WHERE to_group=$1 AND completed=$2", id, true)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
        return nil, err
    }
    defer rows.Close()
    var list []int
    for rows.Next() {
        var owner int
        if err := rows.Scan(&owner); err != nil {
            http.Error(w, "scan error", http.StatusInternalServerError)
            return nil, err
        }
        list = append(list, owner)
    }
    if err := rows.Err(); err != nil {
        http.Error(w, "rows error", http.StatusInternalServerError)
        return nil, err
    }
    return list, nil
}

func qAdmin(conn *pgxpool.Pool, id int, owner int) Group {
    var i Group
    err := conn.QueryRow(context.Background(),
        "SELECT id,owner,completed FROM groups WHERE id=$1 AND owner=$2 AND completed=$3", id, owner, true).
        Scan(&i.Id, &i.Owner, &i.Completed)
    if err != nil && !errors.Is(err, pgx.ErrNoRows) {
        log.Printf("chat: qAdmin: %v", err)
    }
    return i
}

func qGroup(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(), "SELECT * FROM groups WHERE completed=$1", true)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qUsGroup(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(), "SELECT * FROM groups WHERE owner=$1", owner)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}

func qGrChat(w http.ResponseWriter, conn *pgxpool.Pool, toGroup int) (pgx.Rows, error) {
    rows, err := conn.Query(context.Background(),
        "SELECT * FROM msggroups WHERE to_group=$1 AND completed=$2", toGroup, true)
    if err != nil {
        http.Error(w, "db query error", http.StatusInternalServerError)
    }
    return rows, err
}