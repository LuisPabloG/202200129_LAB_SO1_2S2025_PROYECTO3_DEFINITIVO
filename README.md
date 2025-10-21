# Proyecto 3 - SOPES: Arquitectura Distribuida con Kubernetes

## Información General

- **Carnet**: 202200129
- **Municipio Asignado**: Chinautla (último dígito: 9)
- **Registro Zot**: 34.31.7.251:5000
- **Cluster GKE**: sopes1 (us-central1-c)
- **Proyecto GCP**: proyecto-3-475405

## Estructura del Proyecto

```
proyecto3/
├── rust-api/              # API REST en Rust
├── go-services/           # Servicios en Go
│   ├── grpc-client/      # Cliente gRPC
│   ├── grpc-server/      # Servidor gRPC + Writers
│   ├── kafka-consumer/   # Consumidor Kafka
│   └── rabbitmq-consumer/# Consumidor RabbitMQ
├── kubernetes/            # Manifiestos K8s
├── locust/               # Generador de carga
├── proto/                # Definiciones Proto
├── build-and-push.sh     # Script de construcción
└── deploy.sh             # Script de despliegue
```

## Instalación y Despliegue

### Paso 1: Construir y Subir Imágenes a Zot

Ejecuta en tu máquina local:

```bash
cd /home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3
./build-and-push.sh
```

Este script:
1. Compila la API Rust
2. Compila cada servicio Go
3. Construye las imágenes Docker
4. Las sube al registro Zot

### Paso 2: Desplegar en GKE

En **Google Cloud Shell**, ejecuta:

```bash
# Configurar conexión a cluster (ya debería estar hecha)
gcloud container clusters get-credentials sopes1 --zone us-central1-c --project proyecto-3-475405

# Descargar el repositorio si es necesario
cd ~/proyecto3

# Aplicar los manifiestos
kubectl apply -f kubernetes/

# Verificar el despliegue
kubectl get all -n sopes3
kubectl get all -n messaging
```

## Componentes

### 1. API REST (Rust)
- **Endpoint**: POST /tweets
- **Payload**: 
  ```json
  {
    "municipality": "chinautla",
    "temperature": 25,
    "humidity": 60,
    "weather": "sunny"
  }
  ```
- **Escala**: HPA (1-3 réplicas, CPU > 30%)

### 2. gRPC Services (Go)
- **Client**: Conecta con Rust API, invoca gRPC Server
- **Server**: Publica a Kafka y RabbitMQ
- **Réplicas**: 1-2

### 3. Message Brokers
- **Kafka**: Con Zookeeper
- **RabbitMQ**: Con management UI

### 4. Consumidores (Go)
- **Kafka Consumer**: Lee de Kafka, almacena en Valkey
- **RabbitMQ Consumer**: Lee de RabbitMQ, almacena en Valkey

### 5. Base de Datos
- **Valkey**: 2 réplicas con persistencia
- **Datos**: Contadores de clima y tweets completos

### 6. Visualización
- **Grafana**: Dashboard de métricas
- **Puerto**: 3000 (accesible vía LoadBalancer)

## Pruebas

### Generar Carga con Locust

```bash
cd locust
locust -f locustfile.py --host=http://<INGRESS_IP>
```

Luego acceder a: http://localhost:8089

**Configuración sugerida**:
- Users: 10
- Spawn rate: 1
- Duration: Personalizado

### Monitoreo en Grafana

1. Obtener IP de Grafana:
   ```bash
   kubectl get svc grafana -n sopes3
   ```

2. Acceder a: http://<GRAFANA_IP>:3000
   - Usuario: admin
   - Contraseña: admin

3. Dashboard mostrará:
   - Total de reportes por condición climática
   - Municipio: Chinautla

## Namespaces

- **sopes3**: Componentes principales (Rust API, gRPC, Consumidores, Valkey, Grafana, Ingress)
- **messaging**: Message brokers (Kafka, Zookeeper, RabbitMQ)

## Variables de Entorno

### Rust API
- Ninguna requerida (usa valores por defecto)

### gRPC Client
- `GRPC_SERVER_ADDR`: grpc-server:50051

### gRPC Server
- `KAFKA_URL`: kafka:9092
- `RABBITMQ_URL`: amqp://guest:guest@rabbitmq:5672/

### Consumidores
- `KAFKA_URL` / `RABBITMQ_URL`: Según broker
- `REDIS_URL`: valkey:6379

## Troubleshooting

### Las imágenes no se construyen
```bash
# Verificar que tenemos Rust, Go y Docker
rustc --version
go version
docker version
```

### El cluster no se conecta
```bash
# Verificar credenciales de GCP
gcloud auth list
gcloud config list

# Reconectar
gcloud container clusters get-credentials sopes1 --zone us-central1-c --project proyecto-3-475405
```

### Pods no están listos
```bash
# Ver logs
kubectl logs -n sopes3 -l app=rust-api --tail=50

# Ver eventos
kubectl describe pod -n sopes3 -l app=rust-api
```

## Notas Importantes

- ⚠️ **No configurar HPA antes de la evaluación**: El auxiliar lo pedirá en la sesión presencial
- 📊 **Base de datos debe comenzar vacía**: Para demostración en vivo
- 🔒 **Registry es privado**: Usar credenciales de Zot si es necesario
- 🌍 **Municipio**: Todos los tweets deben ser de Chinautla

## Próximos Pasos

1. ✅ Construir imágenes (local)
2. ✅ Subir a Zot (local)
3. ⏳ Desplegar en GKE (Cloud Shell)
4. ⏳ Configurar Ingress (Cloud Shell)
5. ⏳ Ejecutar Locust (local)
6. ⏳ Verificar Grafana (navegador)
