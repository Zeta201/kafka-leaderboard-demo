package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"leaderboard-service/internal/kafka"
	"leaderboard-service/internal/models"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	broker := os.Getenv("KAFKA_BROKER")
	topic := os.Getenv("KAFKA_TOPIC")
	fmt.Println("Kafka topic:", topic)

	producer := kafka.NewProducer([]string{broker}, topic)
	defer producer.Close()

	log.Println("🎮 Game service started. Publishing score events...")

	users := []string{"Alice", "Bob", "Charlie", "Diana", "Eve"}
	gameID := "snake"

	for i := 0; i < 20; i++ {
		user := users[i%len(users)]
		event := models.ScoreEvent{
			UserID: user,
			GameID: gameID,
			Delta:  float64((i + 1) * 10),
		}

		if err := producer.PublishScore(context.Background(), event); err != nil {
			log.Printf("❌ Failed to publish event: %v", err)
		} else {
			log.Printf("✅ Published event: %+v", event)
		}

		time.Sleep(1 * time.Second)
	}

	log.Println("🎮 Game service finished publishing demo events")
}
