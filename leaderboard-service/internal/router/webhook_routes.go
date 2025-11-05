package router

import (
	"encoding/json"
	"net/http"

	"leaderboard-service/internal/models"
	"leaderboard-service/internal/webhook"

	"github.com/go-chi/chi"
)

// Existing backend webhooks
func NewWebhookRoutes(r chi.Router, wh *webhook.Registry) {
	r.Post("/v1/webhooks/{gameID}", func(w http.ResponseWriter, r *http.Request) {
		gameID := chi.URLParam(r, "gameID")

		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		wh.Register(gameID, body.URL)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Webhook registered"))
	})
}

func NewFrontendWebhookRoute(r chi.Router, hub *webhook.Hub) {
	r.Post("/v1/webhooks/frontend/{gameID}", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			UserID string  `json:"user_id"`
			GameID string  `json:"game_id"`
			Delta  float64 `json:"delta"`
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Convert to models.ScoreEvent
		event := models.ScoreEvent{
			UserID: payload.UserID,
			GameID: payload.GameID,
			Delta:  payload.Delta,
		}

		// Broadcast the event to all connected frontend clients
		hub.Broadcast(event.GameID, event)

		w.WriteHeader(http.StatusOK)
	})
}
