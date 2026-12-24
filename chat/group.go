package chat

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"m/authtoken"
	"m/connect"
	"m/options"
)

func GrMsg(w http.ResponseWriter, r *http.Request) {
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
	members, err := qSscGrChUs(w, pg.Pool, id)
	if err != nil {
		return
	}
	admin := qAdmin(pg.Pool, id, cls.User_id)
	if !options.InSlice(cls.User_id, members) && !options.OkBool(cls.User_id, admin.Owner) {
		http.Error(w, "forbidden: not a group member", http.StatusForbidden)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("chat: upgrade:", err)
		return
	}
	c := groupHub.register(id, conn)
	defer groupHub.unregister(c)
	c.configureRead()

	const sqlstr = "INSERT INTO msggroups (coming, owner, to_group, completed, created_at) VALUES ($1,$2,$3,$4,now())"
	for {
		var msg Message
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		if strings.TrimSpace(msg.Message) == "" {
			continue
		}
		msg.Username = cls.Email
		msg.Creation = time.Now().UTC().Format(time.RFC3339)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := pg.Pool.Exec(ctx, sqlstr, msg.Message, cls.User_id, id, true)
		cancel()
		if err != nil {
			log.Println("chat: insert msggroups:", err)
			break
		}
		groupHub.broadcast(id, msg)
	}
}