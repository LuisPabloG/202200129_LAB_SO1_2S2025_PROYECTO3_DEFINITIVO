#!/bin/bash

# Variables
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
KUBE_CONFIG="${KUBECONFIG:-.kube/config}"

echo "=== Deploying to Kubernetes ==="

# Apply namespace and message brokers
echo "[1/5] Deploying message brokers..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/message-brokers.yaml"

# Wait for brokers to be ready
echo "Waiting for brokers to be ready..."
sleep 10

# Apply Valkey
echo "[2/5] Deploying Valkey..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/valkey.yaml"

# Apply Rust API
echo "[3/5] Deploying Rust API..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/rust-api.yaml"

# Apply gRPC Services
echo "[4/5] Deploying gRPC Services..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/grpc-services.yaml"

# Apply Consumers
echo "[5/5] Deploying Consumers..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/consumers.yaml"

# Apply Ingress
echo "[6/6] Deploying Ingress..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/ingress.yaml"

# Apply Grafana
echo "[7/7] Deploying Grafana..."
kubectl apply -f "$PROJECT_ROOT/kubernetes/grafana.yaml"

echo -e "\n=== Checking deployment status ==="
kubectl get all -n sopes3
kubectl get all -n messaging

echo -e "\n=== Deployment complete! ==="
echo "To check Grafana service:"
echo "  kubectl get svc -n sopes3 | grep grafana"
