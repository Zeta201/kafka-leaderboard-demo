package leaderboard

import (
	"context"
	"encoding/json"
	"leaderboard-service/internal/redis"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
)

type Handler struct {
	RedisClient *redis.Client
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/{gameID}", h.GetLeaderboard)
}

func (h *Handler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	gameID := chi.URLParam(r, "gameID")
	limit := 10
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil {
			limit = l
		}
	}

	ctx := context.Background()
	key := "leaderboard:" + gameID

	results, err := h.RedisClient.ZRevRangeWithScores(ctx, key, 0, int64(limit-1)).Result()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type Entry struct {
		UserID string  `json:"user_id"`
		Score  float64 `json:"score"`
	}

	entries := make([]Entry, 0, len(results))
	for _, r := range results {
		entries = append(entries, Entry{
			UserID: r.Member.(string),
			Score:  r.Score,
		})
	}

	json.NewEncoder(w).Encode(entries)
}
