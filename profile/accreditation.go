package profile

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"m/authtoken"
	"m/connect"
	"m/render"
)

func Signup(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/signup.html", "./tpl/base.html")
	case http.MethodPost:
		username := strings.TrimSpace(r.FormValue("username"))
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if username == "" || email == "" || password == "" {
			http.Error(w, "username, email и password обязательны", http.StatusBadRequest)
			return
		}
		if _, err := mail.ParseAddress(email); err != nil {
			http.Error(w, "некорректный email", http.StatusBadRequest)
			return
		}
		if len(password) > 72 { // предел bcrypt
			http.Error(w, "пароль длиннее 72 байт", http.StatusBadRequest)
			return
		}
		hash, err := hashPassword(password) // ошибка больше не игнорируется
		if err != nil {
			http.Error(w, "hash error", http.StatusInternalServerError)
			return
		}
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err = pg.Pool.Exec(context.Background(),
			"INSERT INTO users (username,email,password,created_at) VALUES ($1,$2,$3,now())",
			username, email, hash)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				http.Error(w, "username или email уже заняты", http.StatusConflict)
				return
			}
			http.Error(w, "insert error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/alluser", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpName(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	i, err := profilUser(w, pg.Pool, cls)
	if err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/profile/update_name.html", "./tpl/base.html")
	case http.MethodPost:
		username := strings.TrimSpace(r.FormValue("username"))
		if username == "" {
			http.Error(w, "username обязателен", http.StatusBadRequest)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"UPDATE users SET username=$2, updated_at=now() WHERE user_id=$1", cls.User_id, username)
		if err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/alluser", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpPass(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	i, err := profilUser(w, pg.Pool, cls)
	if err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/profile/update_password.html", "./tpl/base.html")
	case http.MethodPost:
		password := r.FormValue("password")
		if password == "" || len(password) > 72 {
			http.Error(w, "пароль пуст или длиннее 72 байт", http.StatusBadRequest)
			return
		}
		hash, err := hashPassword(password)
		if err != nil {
			http.Error(w, "hash error", http.StatusInternalServerError)
			return
		}
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE users SET password=$2, updated_at=now() WHERE user_id=$1", cls.User_id, hash)
		if err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/alluser", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func EmailSend(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	i, err := profilUser(w, pg.Pool, cls)
	if err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/profile/send_email.html", "./tpl/base.html")
	case http.MethodPost:
		email := strings.TrimSpace(r.FormValue("email"))
		if _, err := mail.ParseAddress(email); err != nil {
			http.Error(w, "некорректный email", http.StatusBadRequest)
			return
		}
		token, err := authtoken.BuildSend(w, email)
		if err != nil {
			return
		}
		if err := emailSend(r, token, email); err != nil {
			http.Error(w, "send email error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/alluser", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// VerifyEmail: GET показывает страницу подтверждения, изменение — только POST.
// Раньше email менялся по GET-ссылке (CSRF).
func VerifyEmail(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	vcls, err := authtoken.VerifySendToken(w, r.URL.Query().Get("veri"))
	if vcls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/profile/verification.html", "./tpl/base.html")
	case http.MethodPost:
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"UPDATE users SET email=$2, updated_at=now() WHERE user_id=$1", cls.User_id, vcls.Email)
		if err != nil {
			http.Error(w, "update error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/alluser", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func DelUs(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		data := struct{ Items string }{Items: cls.Email}
		render.Page(w, data, "./tpl/navbar.html", "./tpl/profile/delete.html", "./tpl/base.html")
	case http.MethodPost:
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"DELETE FROM users WHERE user_id=$1", cls.User_id)
		if err != nil {
			http.Error(w, "delete error", http.StatusInternalServerError)
			return
		}
		// Чистим ключи удалённого пользователя.
		_ = os.RemoveAll(filepath.Join(keyDir, cls.Email))
		http.Redirect(w, r, "/alluser", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}