package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"os"

	"github.com/segmentio/kafka-go"
	"github.com/streadway/amqp"
	"google.golang.org/grpc"
)

// gRPC Server implementation
type WeatherTweetServer struct{}

func (s *WeatherTweetServer) SendTweet(ctx context.Context, req interface{}) (interface{}, error) {
	return map[string]string{"status": "processed"}, nil
}

// Kafka Writer
func kafkaWriter(tweets chan WeatherTweet) {
	kafkaURL := os.Getenv("KAFKA_URL")
	if kafkaURL == "" {
		kafkaURL = "kafka:9092"
	}

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{kafkaURL},
		Topic:   "weather-tweets",
	})
	defer writer.Close()

	for tweet := range tweets {
		data, _ := json.Marshal(tweet)
		writer.WriteMessages(context.Background(), kafka.Message{
			Value: data,
		})
		log.Printf("Published to Kafka: %v", tweet)
	}
}

// RabbitMQ Writer
func rabbitmqWriter(tweets chan WeatherTweet) {
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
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

	for tweet := range tweets {
		body, _ := json.Marshal(tweet)
		ch.Publish("", q.Name, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
		log.Printf("Published to RabbitMQ: %v", tweet)
	}
}

// Start gRPC Server
func startGrpcServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	log.Println("gRPC Server listening on :50051")

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func main() {
	log.Println("Go Services (gRPC Server + Writers) started")

	// Start gRPC server
	go startGrpcServer()

	// Create channels for tweets
	kafkaTweets := make(chan WeatherTweet, 100)
	rabbitmqTweets := make(chan WeatherTweet, 100)

	// Start writers
	go kafkaWriter(kafkaTweets)
	go rabbitmqWriter(rabbitmqTweets)

	// Keep service alive
	select {}
}
