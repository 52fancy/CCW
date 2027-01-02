package main

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 16384,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		// 只允许同源页面建立 WebSocket（cookie 会随握手自动携带）。
		host := r.Host
		if origin == "http://"+host || origin == "https://"+host {
			return true
		}
		return false
	},
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{Send: make(chan []byte, 256)}
	s.hub.Register(client)

	done := make(chan struct{})
	// 写循环
	go func() {
		defer close(done)
		for msg := range client.Send {
			_ = conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		}
	}()
	// 读循环：只做保活（处理 ping / close）
	go func() {
		conn.SetReadLimit(1 << 20)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				_ = conn.Close()
				return
			}
		}
	}()
	go func() {
		<-done
		s.hub.Unregister(client)
		_ = conn.Close()
	}()
}
