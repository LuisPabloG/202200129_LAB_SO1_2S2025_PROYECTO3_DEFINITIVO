package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/streadway/amqp"
)

// Kafka Consumer
func kafkaConsumer() {
	kafkaURL := os.Getenv("KAFKA_URL")
	if kafkaURL == "" {
		kafkaURL = "kafka:9092"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "valkey:6379"
	}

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

		// Store in Valkey with expiration
		key := fmt.Sprintf("tweet:%s:%d", tweet["municipality"], time.Now().Unix())
		rdb.Set(context.Background(), key, string(msg.Value), 24*time.Hour)

		log.Printf("Stored in Valkey (Kafka): %v", tweet)
	}
}

// RabbitMQ Consumer
func rabbitmqConsumer() {
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "valkey:6379"
	}

	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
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

	for msg := range msgs {
		var tweet map[string]interface{}
		if err := json.Unmarshal(msg.Body, &tweet); err != nil {
			log.Printf("Error unmarshaling tweet: %v", err)
			continue
		}

		// Store in Valkey with expiration
		key := fmt.Sprintf("tweet:%s:%d", tweet["municipality"], time.Now().Unix())
		rdb.Set(context.Background(), key, string(msg.Body), 24*time.Hour)

		log.Printf("Stored in Valkey (RabbitMQ): %v", tweet)
	}
}

func main() {
	consumerType := os.Getenv("CONSUMER_TYPE")
	if consumerType == "" {
		consumerType = "kafka"
	}

	if consumerType == "kafka" {
		log.Println("Starting Kafka Consumer")
		kafkaConsumer()
	} else if consumerType == "rabbitmq" {
		log.Println("Starting RabbitMQ Consumer")
		rabbitmqConsumer()
	}
}
