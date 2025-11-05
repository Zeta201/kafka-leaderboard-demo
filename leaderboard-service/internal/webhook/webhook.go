package webhook

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"leaderboard-service/internal/models"
)

type Registry struct {
	mu        sync.Mutex
	endpoints map[string][]string // gameID -> []URLs
}

func NewRegistry() *Registry {
	return &Registry{
		endpoints: make(map[string][]string),
	}
}

func (r *Registry) Register(gameID, url string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.endpoints[gameID] = append(r.endpoints[gameID], url)
}

func (r *Registry) Notify(event models.ScoreEvent) {
	r.mu.Lock()
	urls := append([]string{}, r.endpoints[event.GameID]...)
	r.mu.Unlock()

	data, _ := json.Marshal(event)
	for _, url := range urls {
		go func(u string) {
			resp, err := http.Post(u, "application/json", bytes.NewReader(data))
			if err != nil {
				log.Printf("Webhook POST failed: %v", err)
				return
			}
			resp.Body.Close()
		}(url)
	}
}
