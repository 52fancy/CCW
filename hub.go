package main

import (
	"encoding/json"
	"sync"
)

// Client 是一个 WebSocket 订阅者。
type Client struct {
	Send chan []byte
}

// Hub 广播所有会话事件（单管理员场景，全量广播，前端按 conversationId 过滤）。
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: map[*Client]struct{}{}}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.Send)
	}
	h.mu.Unlock()
}

// Broadcast 把消息序列化后广播给所有连接；发送慢的连接直接跳过（客户端重连后走 HTTP 拉取补齐）。
func (h *Hub) Broadcast(msg any) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		select {
		case c.Send <- data:
		default:
		}
	}
}
