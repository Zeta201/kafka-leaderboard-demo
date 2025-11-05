package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"leaderboard-service/internal/kafka"
	"leaderboard-service/internal/redis"

	"github.com/joho/godotenv"
)

func main() {
    _ = godotenv.Load()

    brokers := []string{os.Getenv("KAFKA_BROKER")}
    topic := os.Getenv("KAFKA_TOPIC")
    groupID := os.Getenv("KAFKA_GROUP_ID")
    redisAddr := os.Getenv("REDIS_ADDR")
    redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

    rdb := redis.NewClient(redisAddr, redisDB)
    consumer := kafka.NewConsumer(brokers, topic, groupID, rdb)

    log.Println("📊 Leaderboard updater started... Listening to Kafka.")
    if err := consumer.ListenAndUpdate(context.Background()); err != nil {
        log.Fatalf("❌ Consumer error: %v", err)
    }
}
