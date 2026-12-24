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

func UsMsg(w http.ResponseWriter, r *http.Request) {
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
	members, err := qSscChUs(w, pg.Pool, id)
	if err != nil {
		return
	}
	if !options.InSlice(cls.User_id, members) {
		http.Error(w, "forbidden: not a member of this subscription", http.StatusForbidden)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("chat: upgrade:", err)
		return
	}
	c := userHub.register(id, conn)
	defer userHub.unregister(c)
	c.configureRead()

	const sqlstr = "INSERT INTO msguser (coming, owner, to_user, completed, created_at) VALUES ($1,$2,$3,$4,now())"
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
			log.Println("chat: insert msguser:", err)
			break
		}
		userHub.broadcast(id, msg)
	}
}