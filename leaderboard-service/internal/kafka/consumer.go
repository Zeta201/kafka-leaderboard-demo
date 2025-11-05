package kafka

import (
	"context"
	"encoding/json"
	"log"

	"leaderboard-service/internal/models"
	"leaderboard-service/internal/redis"
	"leaderboard-service/internal/webhook"

	"github.com/segmentio/kafka-go"
)

// Consumer with optional webhook and optional frontend hub
type Consumer struct {
	reader  *kafka.Reader
	redis   *redis.Client
	webhook *webhook.Registry
	hub     *webhook.Hub // <-- new
}

// Constructor for API (with webhooks and optional hub)
func NewConsumerWithWebhooks(brokers []string, topic, groupID string, rdb *redis.Client, wh *webhook.Registry, hub *webhook.Hub) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  brokers,
			Topic:    topic,
			GroupID:  groupID,
			MinBytes: 10e3,
			MaxBytes: 10e6,
		}),
		redis:   rdb,
		webhook: wh,
		hub:     hub,
	}
}

// Constructor for updater (no webhooks, no hub)
func NewConsumer(brokers []string, topic, groupID string, rdb *redis.Client) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  brokers,
			Topic:    topic,
			GroupID:  groupID,
			MinBytes: 10e3,
			MaxBytes: 10e6,
		}),
		redis: rdb,
	}
}

func (c *Consumer) ListenAndUpdate(ctx context.Context) error {
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			return err
		}

		var event models.ScoreEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("Invalid message: %v", err)
			continue
		}

		log.Printf("⚡ Received: %+v", event)

		// Update Redis leaderboard
		if err := redis.UpdateScore(ctx, c.redis, event.GameID, event.UserID, event.Delta); err != nil {
			log.Printf("Redis update failed: %v", err)
		}

		// Notify backend webhooks
		if c.webhook != nil {
			c.webhook.Notify(event)
		}

		// Broadcast to frontend WebSocket clients
		if c.hub != nil {
			c.hub.Broadcast(event.GameID, event) // event has UserID, GameID, Delta
		}
		
	}
}
