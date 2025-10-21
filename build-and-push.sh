#!/bin/bash

# Variables
ZOT_REGISTRY="34.31.7.251:5000"
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "=== Building and Pushing Images to Zot Registry ==="
echo "Registry: $ZOT_REGISTRY"
echo "Project Root: $PROJECT_ROOT"

# Build and push Rust API
echo -e "\n[1/5] Building Rust API..."
cd "$PROJECT_ROOT/rust-api"
docker build -t $ZOT_REGISTRY/rust-api:latest .
docker push $ZOT_REGISTRY/rust-api:latest
echo "✓ Rust API pushed"

# Build and push gRPC Client
echo -e "\n[2/5] Building gRPC Client..."
cd "$PROJECT_ROOT/go-services/grpc-client"
go mod tidy 2>/dev/null || true
docker build -t $ZOT_REGISTRY/grpc-client:latest .
docker push $ZOT_REGISTRY/grpc-client:latest
echo "✓ gRPC Client pushed"

# Build and push gRPC Server
echo -e "\n[3/5] Building gRPC Server..."
cd "$PROJECT_ROOT/go-services/grpc-server"
go mod tidy 2>/dev/null || true
docker build -t $ZOT_REGISTRY/grpc-server:latest .
docker push $ZOT_REGISTRY/grpc-server:latest
echo "✓ gRPC Server pushed"

# Build and push Kafka Consumer
echo -e "\n[4/5] Building Kafka Consumer..."
cd "$PROJECT_ROOT/go-services/kafka-consumer"
go mod tidy 2>/dev/null || true
docker build -t $ZOT_REGISTRY/kafka-consumer:latest .
docker push $ZOT_REGISTRY/kafka-consumer:latest
echo "✓ Kafka Consumer pushed"

# Build and push RabbitMQ Consumer
echo -e "\n[5/5] Building RabbitMQ Consumer..."
cd "$PROJECT_ROOT/go-services/rabbitmq-consumer"
go mod tidy 2>/dev/null || true
docker build -t $ZOT_REGISTRY/rabbitmq-consumer:latest .
docker push $ZOT_REGISTRY/rabbitmq-consumer:latest
echo "✓ RabbitMQ Consumer pushed"

echo -e "\n=== All images built and pushed successfully! ==="
