package chat

import (
	"net/http"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

func UsChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	detail, err := qSscChUs(w, pg.Pool, id)
	if err != nil {
		return
	}
	if !options.InSlice(cls.User_id, detail) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	inUsers, err := idUs(w, pg.Pool, detail)
	if err != nil {
		return
	}
	rows, err := qUsCh(w, pg.Pool, id, detail) // FIX: без повторного запроса подписки
	if err != nil {
		return
	}
	list, err := usChat(w, rows)
	if err != nil {
		return
	}

	type ListData struct {
		Ssc    int
		I      []*MsgUser
		Uid    int
		Uemail string
		T      []*ChUser
	}
	data := ListData{Ssc: id, I: list, Uid: cls.User_id, Uemail: cls.Email, T: inUsers}
	render.Page(w, data, "./tpl/navbar.html", "./tpl/chat/user.html", "./tpl/base.html")
}

func GrChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	idname, err := idGroup(w, pg.Pool, id)
	if err != nil {
		return
	}
	owner := cls.User_id
	members, err := qSscGrChUs(w, pg.Pool, id)
	if err != nil {
		return
	}
	admin := qAdmin(pg.Pool, id, owner)
	if !options.InSlice(owner, members) && !options.OkBool(owner, admin.Owner) {
		http.Error(w, "forbidden: not a group member", http.StatusForbidden)
		return
	}
	rows, err := qGrChat(w, pg.Pool, id)
	if err != nil {
		return
	}
	list, err := groupChat(w, rows)
	if err != nil {
		return
	}

	type ListData struct {
		I []*MsgGroup
		D Group
	}
	render.Page(w, ListData{I: list, D: idname},
		"./tpl/navbar.html", "./tpl/chat/group.html", "./tpl/base.html")
}

func GrAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qGroup(w, pg.Pool)
	if err != nil {
		return
	}
	list, err := allGroup(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/chat/all_group.html", "./tpl/base.html")
}

func GrOwr(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.ListToken(w, r)
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	if cls != nil && cls.User_id > 0 && err == nil {
		rows, err := qUsGroup(w, pg.Pool, cls.User_id)
		if err != nil {
			return
		}
		list, err := userGroup(w, rows)
		if err != nil {
			return
		}
		render.Page(w, list, "./tpl/navbar.html", "./tpl/chat/all_owr_group.html", "./tpl/base.html")
		return
	}
	rows, err := qGroup(w, pg.Pool)
	if err != nil {
		return
	}
	list, err := allGroup(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/chat/all.html", "./tpl/base.html")
}

func DetGr(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	i, err := idGroup(w, pg.Pool, id)
	if err != nil {
		return
	}
	cls := authtoken.WhoisWho(w, r)

	type ListData struct {
		Auth string
		I    Group
	}
	render.Page(w, ListData{Auth: cls.Email, I: i},
		"./tpl/navbar.html", "./tpl/chat/detail.html", "./tpl/base.html")
}

func HomeChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	render.Page(w, nil, "./tpl/navbar.html", "./tpl/chat/index.html", "./tpl/base.html")
}