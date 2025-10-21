#!/bin/bash

set -e

# Variables
ZOT_REGISTRY="34.31.7.251:5000"
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOGFILE="$PROJECT_ROOT/build.log"

# Color codes
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Logging function
log() {
    echo -e "${GREEN}[$(date +'%H:%M:%S')]${NC} $1" | tee -a "$LOGFILE"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1" | tee -a "$LOGFILE"
    exit 1
}

warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" | tee -a "$LOGFILE"
}

# Start
log "=========================================="
log "Build and Push Script"
log "=========================================="
log "Registry: $ZOT_REGISTRY"
log "Project Root: $PROJECT_ROOT"
log ""

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    error "Docker is not running. Please start Docker."
fi

log "✓ Docker is running"

# Build Rust API
log ""
log "========== [1/5] Building Rust API =========="
cd "$PROJECT_ROOT/rust-api"

if [ -f "Cargo.lock" ]; then
    log "Found Cargo.lock, cleaning..."
    rm -f Cargo.lock
fi

log "Running cargo build --release..."
cargo build --release 2>&1 | tail -20 >> "$LOGFILE"

if [ ! -f "target/release/rust-api" ]; then
    error "Rust API binary not found after build"
fi

log "✓ Rust API compiled successfully"

log "Building Docker image..."
docker build -t $ZOT_REGISTRY/rust-api:latest . || error "Docker build failed"

log "Pushing to Zot..."
docker push $ZOT_REGISTRY/rust-api:latest || error "Docker push failed"
log "✓ Rust API pushed"

# Build Go Services
for SERVICE in grpc-client grpc-server kafka-consumer rabbitmq-consumer; do
    case $SERVICE in
        grpc-client) NUM=2;;
        grpc-server) NUM=3;;
        kafka-consumer) NUM=4;;
        rabbitmq-consumer) NUM=5;;
    esac
    
    log ""
    log "========== [$NUM/5] Building $SERVICE =========="
    cd "$PROJECT_ROOT/go-services/$SERVICE"
    
    # Tidy modules
    log "Tidying Go modules..."
    go mod tidy || warning "go mod tidy had issues"
    
    log "Downloading dependencies..."
    go mod download 2>&1 | tail -5 >> "$LOGFILE"
    
    log "Building Docker image..."
    docker build -t $ZOT_REGISTRY/$SERVICE:latest . || error "Docker build failed for $SERVICE"
    
    log "Pushing to Zot..."
    docker push $ZOT_REGISTRY/$SERVICE:latest || error "Docker push failed for $SERVICE"
    log "✓ $SERVICE pushed"
done

log ""
log "=========================================="
log "✓ ALL IMAGES BUILT AND PUSHED SUCCESSFULLY!"
log "=========================================="
log ""
log "Next steps:"
log "1. Connect to your GKE cluster:"
log "   gcloud container clusters get-credentials sopes1 --zone us-central1-c --project proyecto-3-475405"
log ""
log "2. Deploy to Kubernetes:"
log "   $PROJECT_ROOT/deploy.sh"
log ""

echo "Build log saved to: $LOGFILE"
