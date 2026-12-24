package profile

import (
	"net/http"

	"m/authtoken"
	"m/connect"
	"m/render"
)

func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { // "/" в ServeMux — catch-all
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	render.Page(w, nil, "./tpl/navbar.html", "./tpl/index.html", "./tpl/base.html")
}

func Alluser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}

	rows, err := qAllProfile(r.Context(), w, pg.Pool)
	if err != nil {
		return
	}
	defer rows.Close()

	cls := authtoken.WhoisWho(w, r)
	if cls == nil {
		return
	}

	var list []*UserList
	for rows.Next() {
		i := new(UserList)
		if err := rows.Scan(&i.User_id, &i.Username, &i.Email); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		list = append(list, i)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return
	}

	type ListData struct {
		Auth string
		I    []*UserList
	}
	render.Page(w, ListData{Auth: cls.Email, I: list},
		"./tpl/navbar.html", "./tpl/profile/all.html", "./tpl/base.html")
}


/*func Alluser(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {

				pg,e := connect.ConnSql()
		if e != nil { return }
		rows,err := conn.Query("SELECT username,email FROM users")

		if err != nil {
			fmt.Fprintf(w, "Error: Query..! : %+v\n", err)
			return
		}
		defer rows.Close()

		var list []*UserList

		for rows.Next() {
			data := new(UserList)
			err := rows.Scan(&data.Username, &data.Email)

			if err != nil {
				fmt.Fprintf(w, "Error: Scan..! : %+v\n", err)
				return
			}
			list = append(list, data)
		}

		if err = rows.Close(); err != nil {
			fmt.Fprintf(w, "Error: sql..! : %+v\n", err)
		}

		defer conn.Close()

		tpl := template.Must(template.ParseFiles("./tpl/navbar.html", "./tpl/profile/all.html", "./tpl/base.html" ))

		tpl.ExecuteTemplate(w, "base", list)
	}
}*/