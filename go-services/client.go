package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/streadway/amqp"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type WeatherTweet struct {
	Municipality string `json:"municipality"`
	Temperature  int32  `json:"temperature"`
	Humidity     int32  `json:"humidity"`
	Weather      string `json:"weather"`
}

var (
	rustAPIURL     = os.Getenv("RUST_API_URL")
	grpcServerAddr = os.Getenv("GRPC_SERVER_ADDR")
	rabbitmqURL    = os.Getenv("RABBITMQ_URL")
	kafkaURL       = os.Getenv("KAFKA_URL")
	mu             sync.RWMutex
	httpClient     = &http.Client{Timeout: 10 * time.Second}
)

func init() {
	if rustAPIURL == "" {
		rustAPIURL = "http://rust-api:8080"
	}
	if grpcServerAddr == "" {
		grpcServerAddr = "grpc-server:50051"
	}
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
	}
	if kafkaURL == "" {
		kafkaURL = "kafka:9092"
	}
}

func pollRustAPI() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		resp, err := httpClient.Get(rustAPIURL + "/tweets")
		if err != nil {
			log.Printf("Error polling Rust API: %v", err)
			continue
		}
		resp.Body.Close()
	}
}

func publishToRabbitMQ(tweet WeatherTweet) error {
	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("weather_tweets", true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	body, _ := json.Marshal(tweet)
	err = ch.Publish("", q.Name, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})

	return err
}

func publishToKafka(tweet WeatherTweet) error {
	// Simplified Kafka publishing (real implementation would use kafka-go library)
	return nil
}

func callGrpcServer(tweet WeatherTweet) error {
	conn, err := grpc.Dial(grpcServerAddr, grpc.WithInsecure())
	if err != nil {
		return fmt.Errorf("failed to connect to gRPC server: %w", err)
	}
	defer conn.Close()

	// Simulate gRPC call
	_, err = conn.Invoke(context.Background(), "/weathertweet.WeatherTweetService/SendTweet", &emptypb.Empty{}, &emptypb.Empty{})
	return err
}

func processTweets() {
	for {
		// Simulate processing tweets from Rust API
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	log.Println("Go Client Service started")

	// Start polling Rust API in background
	go pollRustAPI()

	// Start processing tweets
	go processTweets()

	// Keep service alive
	select {}
}
