package router

import (
	"net/http"

	"m/chat"
)

func registerChatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/chat", chat.HomeChat)
	mux.HandleFunc("/all-group", chat.GrAll)
	mux.HandleFunc("/all-or-owner-group", chat.GrOwr)
	mux.HandleFunc("/detail-group", chat.DetGr)
	mux.HandleFunc("/creat-group", chat.Creat)
	mux.HandleFunc("/update-group", chat.UpGr)
	mux.HandleFunc("/user", chat.UsChat)
	mux.HandleFunc("/user/us", chat.UsMsg)
	mux.HandleFunc("/group", chat.GrChat)
	mux.HandleFunc("/group/rs", chat.GrMsg)
}
