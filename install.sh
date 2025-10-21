#!/bin/bash

# INSTALACIÓN RÁPIDA DEL PROYECTO 3 SOPES
# Este script automatiza todo el proceso

set -e

echo "=========================================="
echo "PROYECTO 3 SOPES - INSTALACIÓN RÁPIDA"
echo "=========================================="
echo ""

# Variables
CARNET="202200129"
MUNICIPIO="chinautla"
ZOT_IP="34.31.7.251:5000"
PROJECT_ROOT="/home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3"
GCP_PROJECT="proyecto-3-475405"
GKE_CLUSTER="sopes1"
GKE_ZONE="us-central1-c"

echo "Información:"
echo "  Carnet: $CARNET"
echo "  Municipio: $MUNICIPIO"
echo "  Zot Registry: $ZOT_IP"
echo "  GCP Project: $GCP_PROJECT"
echo "  GKE Cluster: $GKE_CLUSTER"
echo ""

# Verificar prerrequisitos
echo "Verificando prerequisitos..."

if ! command -v docker &> /dev/null; then
    echo "❌ Docker no encontrado. Por favor instala Docker."
    exit 1
fi
echo "✓ Docker encontrado"

if ! command -v kubectl &> /dev/null; then
    echo "❌ kubectl no encontrado. Por favor instala kubectl."
    exit 1
fi
echo "✓ kubectl encontrado"

if ! command -v go &> /dev/null; then
    echo "❌ Go no encontrado. Por favor instala Go 1.21+"
    exit 1
fi
echo "✓ Go encontrado"

if ! command -v cargo &> /dev/null; then
    echo "❌ Rust no encontrado. Por favor instala Rust."
    exit 1
fi
echo "✓ Rust encontrado"

echo ""
echo "Fase 1: Construyendo imágenes Docker localmente..."
echo ""

cd "$PROJECT_ROOT"
chmod +x build-local.sh
./build-local.sh

echo ""
echo "Fase 2: Verificando imágenes..."
echo ""

docker images | grep -E '(rust-api|grpc-|kafka-consumer|rabbitmq-consumer)' || echo "⚠️ Algunas imágenes pueden no aparecer en la búsqueda anterior"

echo ""
echo "=========================================="
echo "✓ CONSTRUCCIÓN COMPLETADA"
echo "=========================================="
echo ""
echo "PRÓXIMOS PASOS DESDE GOOGLE CLOUD SHELL:"
echo ""
echo "1. Conectarse al cluster:"
echo "   gcloud container clusters get-credentials $GKE_CLUSTER --zone $GKE_ZONE --project $GCP_PROJECT"
echo ""
echo "2. Desplegar a Kubernetes:"
echo "   cd $PROJECT_ROOT"
echo "   kubectl apply -f kubernetes/"
echo ""
echo "3. Verificar deployments:"
echo "   kubectl get all -n sopes3"
echo "   kubectl get all -n messaging"
echo ""
echo "4. En otra terminal, ejecutar Locust:"
echo "   cd $PROJECT_ROOT/locust"
echo "   locust -f locustfile.py --host=http://<INGRESS_IP>"
echo ""
echo "5. Acceder a Grafana:"
echo "   kubectl port-forward -n sopes3 svc/grafana 3000:3000"
echo "   Abrir: http://localhost:3000"
echo ""
echo "=========================================="
