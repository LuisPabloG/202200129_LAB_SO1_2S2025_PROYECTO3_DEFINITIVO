#!/bin/bash

# Script para construir imágenes Docker localmente
# Después debe subirlas manualmente a Zot desde Google Cloud Shell

set -e

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ZOT_REGISTRY="34.31.7.251:5000"

echo "=========================================="
echo "Building Docker Images Locally"
echo "=========================================="
echo ""

# Build Rust API
echo "[1/5] Building rust-api..."
cd "$PROJECT_ROOT/rust-api"
docker build -t rust-api:latest .
docker tag rust-api:latest $ZOT_REGISTRY/rust-api:latest
echo "✓ Built rust-api"

# Build gRPC Client
echo "[2/5] Building grpc-client..."
cd "$PROJECT_ROOT/go-services/grpc-client"
docker build -t grpc-client:latest .
docker tag grpc-client:latest $ZOT_REGISTRY/grpc-client:latest
echo "✓ Built grpc-client"

# Build gRPC Server
echo "[3/5] Building grpc-server..."
cd "$PROJECT_ROOT/go-services/grpc-server"
docker build -t grpc-server:latest .
docker tag grpc-server:latest $ZOT_REGISTRY/grpc-server:latest
echo "✓ Built grpc-server"

# Build Kafka Consumer
echo "[4/5] Building kafka-consumer..."
cd "$PROJECT_ROOT/go-services/kafka-consumer"
docker build -t kafka-consumer:latest .
docker tag kafka-consumer:latest $ZOT_REGISTRY/kafka-consumer:latest
echo "✓ Built kafka-consumer"

# Build RabbitMQ Consumer
echo "[5/5] Building rabbitmq-consumer..."
cd "$PROJECT_ROOT/go-services/rabbitmq-consumer"
docker build -t rabbitmq-consumer:latest .
docker tag rabbitmq-consumer:latest $ZOT_REGISTRY/rabbitmq-consumer:latest
echo "✓ Built rabbitmq-consumer"

echo ""
echo "=========================================="
echo "✓ ALL IMAGES BUILT SUCCESSFULLY!"
echo "=========================================="
echo ""
echo "Next steps:"
echo "1. Verify images were built:"
echo "   docker images | grep -E '(rust-api|grpc-|kafka-consumer|rabbitmq-consumer)'"
echo ""
echo "2. Save images to files for transfer:"
echo "   docker save rust-api:latest | gzip > rust-api.tar.gz"
echo "   docker save grpc-client:latest | gzip > grpc-client.tar.gz"
echo "   docker save grpc-server:latest | gzip > grpc-server.tar.gz"
echo "   docker save kafka-consumer:latest | gzip > kafka-consumer.tar.gz"
echo "   docker save rabbitmq-consumer:latest | gzip > rabbitmq-consumer.tar.gz"
echo ""
echo "3. OR push directly from Google Cloud (if registry allows insecure connections):"
echo "   gcloud auth configure-docker"
echo "   docker push $ZOT_REGISTRY/rust-api:latest"
echo "   docker push $ZOT_REGISTRY/grpc-client:latest"
echo "   docker push $ZOT_REGISTRY/grpc-server:latest"
echo "   docker push $ZOT_REGISTRY/kafka-consumer:latest"
echo "   docker push $ZOT_REGISTRY/rabbitmq-consumer:latest"
