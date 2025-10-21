package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

func main() {
	kafkaURL := os.Getenv("KAFKA_URL")
	if kafkaURL == "" {
		kafkaURL = "kafka:9092"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "valkey:6379"
	}

	log.Printf("Kafka Consumer connecting to %s, Redis at %s", kafkaURL, redisURL)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaURL},
		Topic:   "weather-tweets",
		GroupID: "weather-consumer-kafka",
	})
	defer reader.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading from Kafka: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		var tweet map[string]interface{}
		if err := json.Unmarshal(msg.Value, &tweet); err != nil {
			log.Printf("Error unmarshaling tweet: %v", err)
			continue
		}

		// Increment weather count
		weather := tweet["weather"].(string)
		key := "weather:" + weather
		rdb.Incr(context.Background(), key)

		// Store full tweet
		tweetKey := "tweet:" + time.Now().Format("2006-01-02 15:04:05")
		rdb.Set(context.Background(), tweetKey, string(msg.Value), 24*time.Hour)

		log.Printf("Stored in Valkey (Kafka): weather=%s", weather)
	}
}
