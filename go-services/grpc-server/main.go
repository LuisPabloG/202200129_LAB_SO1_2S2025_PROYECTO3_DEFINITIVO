package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/streadway/amqp"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct{}

func (s *Server) SendTweet(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	log.Println("SendTweet RPC called")
	return &emptypb.Empty{}, nil
}

func publishToKafka(data map[string]interface{}) error {
	kafkaURL := os.Getenv("KAFKA_URL")
	if kafkaURL == "" {
		kafkaURL = "kafka:9092"
	}

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{kafkaURL},
		Topic:   "weather-tweets",
	})
	defer writer.Close()

	body, _ := json.Marshal(data)
	return writer.WriteMessages(context.Background(), kafka.Message{
		Value: body,
	})
}

func publishToRabbitMQ(data map[string]interface{}) error {
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("weather-tweets", true, false, false, false, nil)
	if err != nil {
		return err
	}

	body, _ := json.Marshal(data)
	return ch.Publish("", q.Name, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}

func main() {
	log.Println("Starting gRPC Server on :50051")

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()

	// Register service (simplified - would use protobuf generated code)
	log.Println("gRPC Server registered")

	// Simulate publishing
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		for range ticker.C {
			tweet := map[string]interface{}{
				"municipality": "chinautla",
				"temperature":  25,
				"humidity":     60,
				"weather":      "sunny",
			}
			publishToKafka(tweet)
			publishToRabbitMQ(tweet)
			log.Println("Published tweet to Kafka and RabbitMQ")
		}
	}()

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
