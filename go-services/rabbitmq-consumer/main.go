package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/streadway/amqp"
)

func main() {
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "valkey:6379"
	}

	log.Printf("RabbitMQ Consumer connecting to %s, Redis at %s", rabbitmqURL, redisURL)

	var conn *amqp.Connection
	var err error
	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(rabbitmqURL)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to RabbitMQ (attempt %d): %v", i+1, err)
		time.Sleep(5 * time.Second)
	}

	if conn == nil {
		log.Fatalf("Could not connect to RabbitMQ after retries")
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("weather-tweets", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to consume: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	log.Println("RabbitMQ Consumer is ready and waiting for messages")

	for msg := range msgs {
		var tweet map[string]interface{}
		if err := json.Unmarshal(msg.Body, &tweet); err != nil {
			log.Printf("Error unmarshaling tweet: %v", err)
			continue
		}

		// Increment weather count
		weather := tweet["weather"].(string)
		key := "weather:" + weather
		rdb.Incr(context.Background(), key)

		// Store full tweet
		tweetKey := "tweet:" + time.Now().Format("2006-01-02 15:04:05")
		rdb.Set(context.Background(), tweetKey, string(msg.Body), 24*time.Hour)

		log.Printf("Stored in Valkey (RabbitMQ): weather=%s", weather)
	}
}
