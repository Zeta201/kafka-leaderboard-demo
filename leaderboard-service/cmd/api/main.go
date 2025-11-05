package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/joho/godotenv"

	"leaderboard-service/internal/kafka"
	"leaderboard-service/internal/redis"
	"leaderboard-service/internal/router"
	"leaderboard-service/internal/webhook"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("REDIS_ADDR")
	db := 0
	if val := os.Getenv("REDIS_DB"); val != "" {
		if dbParsed, err := strconv.Atoi(val); err == nil {
			db = dbParsed
		}
	}
	rdb := redis.NewClient(addr, db)

	// Webhook registry
	wh := webhook.NewRegistry()

	// WebSocket hub for frontend live updates
	hub := webhook.NewHub()

	// Kafka consumer with webhook support
	brokers := []string{os.Getenv("KAFKA_BROKER")}
	topic := os.Getenv("KAFKA_TOPIC")
	groupID := os.Getenv("KAFKA_WEBHOOK_GROUP_ID")
	// Kafka consumer with webhook support + frontend hub
	consumer := kafka.NewConsumerWithWebhooks(brokers, topic, groupID, rdb, wh, hub)
	
	go func() {
		if err := consumer.ListenAndUpdate(context.Background()); err != nil {
			log.Fatalf("Kafka consumer error: %v", err)
		}
	}()
	

	// HTTP routes
	r := chi.NewRouter()
	router.RegisterLeaderboardRoutes(r, rdb)
	router.NewWebhookRoutes(r, wh)
	router.NewFrontendWebhookRoute(r, hub)          // POST webhook for frontend
	r.Get("/ws/leaderboard/{gameID}", hub.HandleWS) // WebSocket endpoint

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Leaderboard API + webhooks + frontend WS running on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}

