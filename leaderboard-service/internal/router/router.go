package router

import (
	"leaderboard-service/internal/leaderboard"
	"leaderboard-service/internal/redis"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
)

func New(redisClient *redis.Client) chi.Router {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	RegisterLeaderboardRoutes(r, redisClient)

	return r
}

func RegisterLeaderboardRoutes(r chi.Router, rdb *redis.Client) {
	r.Route("/v1/leaderboard", func(sub chi.Router) {
		h := &leaderboard.Handler{RedisClient: rdb}
		h.RegisterRoutes(sub)
	})
}
