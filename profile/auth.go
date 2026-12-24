package profile

import (
	"net/http"
	"time"

	"m/authtoken"
	"m/connect"
	"m/render"
)

func Login(w http.ResponseWriter, r *http.Request) {
	loginTpl := []string{"./tpl/navbar.html", "./tpl/auth/login.html", "./tpl/base.html"}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, loginTpl...)
	case http.MethodPost:
		email := r.FormValue("email")
		password := r.FormValue("password")

		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		uid, _, saved, verr := qCredentials(pg.Pool, email)
		if verr.Field != nil {
			render.Page(w, verr, loginTpl...)
			return
		}
		if !checkPass(password, saved) {
			render.Page(w, ValidError{Message: "Неверный email или пароль", Class: "danger"}, loginTpl...)
			return
		}

		// FIX(A): токен с iss/aud/exp через единый выпуск.
		tokenstr, err := authtoken.NewVisitorToken(uid, email, 60*time.Minute)
		if err != nil {
			http.Error(w, "token sign error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "Visitor",
			Value:    tokenstr,
			Path:     "/",
			MaxAge:   3600,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			// Secure: true — включить при HTTPS.
		})
		render.Page(w, ValidError{Message: "login successful", Class: "success"}, loginTpl...)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func AuthToken(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	render.Page(w, cls, "./tpl/navbar.html", "./tpl/auth/auth.html", "./tpl/base.html")
}