package webhook

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"leaderboard-service/internal/models"

	"github.com/go-chi/chi"
	"github.com/gorilla/websocket"
)

type Hub struct {
	clients map[string]map[*websocket.Conn]bool // gameID -> set of clients
	mu      sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*websocket.Conn]bool),
	}
}

func (h *Hub) RegisterGame(gameID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[gameID] == nil {
		h.clients[gameID] = make(map[*websocket.Conn]bool)
	}
}

func (h *Hub) Broadcast(gameID string, event models.ScoreEvent) {
	h.mu.Lock()
	clients := h.clients[gameID]
	h.mu.Unlock()

	data, _ := json.Marshal(event)
	for conn := range clients {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Error writing to client: %v", err)
			conn.Close()
			h.mu.Lock()
			delete(clients, conn)
			h.mu.Unlock()
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
    gameID := chi.URLParam(r, "gameID")
    h.RegisterGame(gameID)

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        http.Error(w, "Failed to upgrade", http.StatusInternalServerError)
        return
    }

    h.mu.Lock()
    h.clients[gameID][conn] = true
    h.mu.Unlock()

    // Read loop to keep connection alive and detect disconnects
    go func() {
        defer func() {
            conn.Close()
            h.mu.Lock()
            delete(h.clients[gameID], conn)
            h.mu.Unlock()
        }()

        for {
            if _, _, err := conn.ReadMessage(); err != nil {
                log.Printf("WebSocket read error: %v", err)
                break
            }
        }
    }()
}

