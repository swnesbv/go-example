package router

import (
	"net/http"

	"m/profile"
)

func registerProfileRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", profile.Home)
	mux.HandleFunc("/alluser", profile.Alluser)
	mux.HandleFunc("/signup", profile.Signup)
	mux.HandleFunc("/login", profile.Login)
	mux.HandleFunc("/en-login", profile.Auth)
	mux.HandleFunc("/who-is-who", profile.Authuser)
	mux.HandleFunc("/auth", profile.AuthToken)
	mux.HandleFunc("/update-name", profile.UpName)
	mux.HandleFunc("/update-password", profile.UpPass)
	mux.HandleFunc("/send-email", profile.EmailSend)
	mux.HandleFunc("/verification", profile.VerifyEmail)
	mux.HandleFunc("/delete-user", profile.DelUs)
}
