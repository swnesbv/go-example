package subscription

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func qsAllSsc(w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT * FROM subscription")
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qsUserAllSsc(w http.ResponseWriter, conn *pgxpool.Pool, toUser int) (pgx.Rows, error) {
	rows, err := conn.Query(context.Background(), "SELECT * FROM subscription WHERE to_user=$1", toUser)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}

func qsGroupAllSsc(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (pgx.Rows, error) {
	// Один запрос с подзапросом вместо двух последовательных.
	rows, err := conn.Query(context.Background(),
		"SELECT * FROM subscription WHERE to_group IN (SELECT id FROM groups WHERE owner=$1)", owner)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}


/*func qsAdminGroupSsc(w http.ResponseWriter, conn *pgxpool.Pool, owner int) (list []int, err error) {

	admin,err := conn.Query(context.Background(), "SELECT id FROM groups WHERE owner=$1", owner)
	if err != nil {
		switch {
			case true:
			fmt.Fprintf(w, "Error: Query..! : %+v\n", err)
			break
		}
		return
	}
	defer admin.Close()

	for admin.Next() {
		i := new(Subscription)
		err = admin.Scan(
			&i.Id,
		)
		if err != nil {
			fmt.Fprintf(w, "Error Scan..! : %+v\n", err)
			return
		}
		list = append(list, i.Id)
	}

	return list,err
}
*/


	// rows, err = db.Query("SELECT s.id, s.title, s.description, s.owner, s.to_user, s.to_group, s.completed, s.created_at, s.updated_at FROM subscription AS s JOIN groups AS r ON s.to_group=r.owner WHERE r.owner=$1", owner)
	// rows, err = db.Query("SELECT s.* FROM subscription AS s JOIN groups AS r ON s.to_group=r.owner WHERE r.owner=$1", owner)