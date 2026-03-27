package service

import (
	"sync"

	"github.com/gorilla/websocket"
)

type connection struct {
	conn *websocket.Conn
}

type WebSocketHub struct {
	mu          sync.RWMutex
	connections map[string]map[*websocket.Conn]bool
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{connections: make(map[string]map[*websocket.Conn]bool)}
}

func (h *WebSocketHub) Register(matchID string, c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.connections[matchID] == nil {
		h.connections[matchID] = make(map[*websocket.Conn]bool)
	}
	h.connections[matchID][c] = true
}

func (h *WebSocketHub) Unregister(matchID string, c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.connections[matchID] != nil {
		delete(h.connections[matchID], c)
		if len(h.connections[matchID]) == 0 {
			delete(h.connections, matchID)
		}
	}
}

func (h *WebSocketHub) Broadcast(matchID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.connections[matchID] {
		c.WriteMessage(websocket.TextMessage, message)
	}
}
