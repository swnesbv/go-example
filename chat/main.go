package chat

import (
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 5 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
	sendBuf    = 32
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		return err == nil && u.Host == r.Host
	},
}

// client — одно соединение с ЕДИНСТВЕННЫМ пишущим горутином.
// FIX(E): gorilla запрещает конкурентную запись в один Conn.
type client struct {
	hub       *hub
	room      int
	conn      *websocket.Conn
	send      chan Message
	closeOnce sync.Once
}

type hub struct {
	mu    sync.RWMutex
	rooms map[int]map[*client]bool
}

func newHub() *hub { return &hub{rooms: make(map[int]map[*client]bool)} }

func (h *hub) register(room int, conn *websocket.Conn) *client {
	c := &client{hub: h, room: room, conn: conn, send: make(chan Message, sendBuf)}
	h.mu.Lock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*client]bool)
	}
	h.rooms[room][c] = true
	h.mu.Unlock()
	go c.writePump()
	return c
}

func (h *hub) unregister(c *client) {
	h.mu.Lock()
	if conns := h.rooms[c.room]; conns != nil {
		delete(conns, c)
		if len(conns) == 0 {
			delete(h.rooms, c.room)
		}
	}
	// close(send) под Lock, чтобы не пересечься с broadcast (RLock).
	c.closeOnce.Do(func() { close(c.send) })
	h.mu.Unlock()
	_ = c.conn.Close()
}

func (h *hub) broadcast(room int, msg Message) {
	h.mu.RLock()
	var slow []*client
	for c := range h.rooms[room] {
		select {
		case c.send <- msg:
		default:
			slow = append(slow, c) // медленный клиент — отключаем
		}
	}
	h.mu.RUnlock()
	for _, c := range slow {
		h.unregister(c)
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.hub.unregister(c)
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// configureRead сбрасывает read-deadline сервера и включает pong-keepalive.
func (c *client) configureRead() {
	c.conn.SetReadLimit(4096)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
}

var (
	userHub  = newHub()
	groupHub = newHub()
)