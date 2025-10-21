# 🚀 COMANDOS PARA GOOGLE CLOUD SHELL

## ⚠️ IMPORTANTE
Copia y pega TODOS estos comandos en tu Google Cloud Shell de una vez.

---

## PASO 1: Crear namespaces

```bash
kubectl create namespace sopes3
kubectl create namespace messaging
```

## PASO 2: Desplegar Message Brokers (Kafka + RabbitMQ)

```bash
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: zookeeper
  namespace: messaging
spec:
  replicas: 1
  selector:
    matchLabels:
      app: zookeeper
  template:
    metadata:
      labels:
        app: zookeeper
    spec:
      containers:
      - name: zookeeper
        image: confluentinc/cp-zookeeper:7.5.0
        ports:
        - containerPort: 2181
        env:
        - name: ZOOKEEPER_CLIENT_PORT
          value: "2181"
---
apiVersion: v1
kind: Service
metadata:
  name: zookeeper
  namespace: messaging
spec:
  selector:
    app: zookeeper
  ports:
  - port: 2181
    targetPort: 2181
  type: ClusterIP
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kafka
  namespace: messaging
spec:
  replicas: 1
  selector:
    matchLabels:
      app: kafka
  template:
    metadata:
      labels:
        app: kafka
    spec:
      containers:
      - name: kafka
        image: confluentinc/cp-kafka:7.5.0
        ports:
        - containerPort: 9092
        env:
        - name: KAFKA_BROKER_ID
          value: "1"
        - name: KAFKA_ZOOKEEPER_CONNECT
          value: "zookeeper:2181"
        - name: KAFKA_ADVERTISED_LISTENERS
          value: "PLAINTEXT://kafka:9092"
        - name: KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR
          value: "1"
---
apiVersion: v1
kind: Service
metadata:
  name: kafka
  namespace: messaging
spec:
  selector:
    app: kafka
  ports:
  - port: 9092
    targetPort: 9092
  type: ClusterIP
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rabbitmq
  namespace: messaging
spec:
  replicas: 1
  selector:
    matchLabels:
      app: rabbitmq
  template:
    metadata:
      labels:
        app: rabbitmq
    spec:
      containers:
      - name: rabbitmq
        image: rabbitmq:3.12-management-alpine
        ports:
        - containerPort: 5672
        - containerPort: 15672
        env:
        - name: RABBITMQ_DEFAULT_USER
          value: "guest"
        - name: RABBITMQ_DEFAULT_PASS
          value: "guest"
---
apiVersion: v1
kind: Service
metadata:
  name: rabbitmq
  namespace: messaging
spec:
  selector:
    app: rabbitmq
  ports:
  - name: amqp
    port: 5672
    targetPort: 5672
  - name: management
    port: 15672
    targetPort: 15672
  type: ClusterIP
EOF
```

**Espera 15 segundos para que los brokers se inicien**

## PASO 3: Desplegar Valkey (Redis)

```bash
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: valkey-pvc
  namespace: sopes3
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: valkey
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: valkey
  template:
    metadata:
      labels:
        app: valkey
    spec:
      containers:
      - name: valkey
        image: valkey/valkey:7.2
        ports:
        - containerPort: 6379
        volumeMounts:
        - name: valkey-storage
          mountPath: /data
        command:
        - valkey-server
        - /data/valkey.conf
        - --save
        - "60"
        - "1000"
      volumes:
      - name: valkey-storage
        persistentVolumeClaim:
          claimName: valkey-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: valkey
  namespace: sopes3
spec:
  selector:
    app: valkey
  ports:
  - port: 6379
    targetPort: 6379
  type: ClusterIP
EOF
```

**Espera 10 segundos**

## PASO 4: Desplegar Rust API

```bash
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rust-api
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: rust-api
  template:
    metadata:
      labels:
        app: rust-api
    spec:
      containers:
      - name: rust-api
        image: 34.31.7.251:5000/rust-api:latest
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
---
apiVersion: v1
kind: Service
metadata:
  name: rust-api
  namespace: sopes3
spec:
  selector:
    app: rust-api
  ports:
  - port: 8080
    targetPort: 8080
  type: ClusterIP
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: rust-api-hpa
  namespace: sopes3
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: rust-api
  minReplicas: 1
  maxReplicas: 3
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 30
EOF
```

## PASO 5: Desplegar gRPC Services

```bash
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: grpc-server
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: grpc-server
  template:
    metadata:
      labels:
        app: grpc-server
    spec:
      containers:
      - name: grpc-server
        image: 34.31.7.251:5000/grpc-server:latest
        imagePullPolicy: Always
        ports:
        - containerPort: 50051
        env:
        - name: KAFKA_URL
          value: "kafka.messaging:9092"
        - name: RABBITMQ_URL
          value: "amqp://guest:guest@rabbitmq.messaging:5672/"
---
apiVersion: v1
kind: Service
metadata:
  name: grpc-server
  namespace: sopes3
spec:
  selector:
    app: grpc-server
  ports:
  - port: 50051
    targetPort: 50051
  type: ClusterIP
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: grpc-client
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: grpc-client
  template:
    metadata:
      labels:
        app: grpc-client
    spec:
      containers:
      - name: grpc-client
        image: 34.31.7.251:5000/grpc-client:latest
        imagePullPolicy: Always
        env:
        - name: GRPC_SERVER_ADDR
          value: "grpc-server:50051"
EOF
```

## PASO 6: Desplegar Consumidores

```bash
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kafka-consumer
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: kafka-consumer
  template:
    metadata:
      labels:
        app: kafka-consumer
    spec:
      containers:
      - name: kafka-consumer
        image: 34.31.7.251:5000/kafka-consumer:latest
        imagePullPolicy: Always
        env:
        - name: KAFKA_URL
          value: "kafka.messaging:9092"
        - name: REDIS_URL
          value: "valkey.sopes3:6379"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rabbitmq-consumer
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: rabbitmq-consumer
  template:
    metadata:
      labels:
        app: rabbitmq-consumer
    spec:
      containers:
      - name: rabbitmq-consumer
        image: 34.31.7.251:5000/rabbitmq-consumer:latest
        imagePullPolicy: Always
        env:
        - name: RABBITMQ_URL
          value: "amqp://guest:guest@rabbitmq.messaging:5672/"
        - name: REDIS_URL
          value: "valkey.sopes3:6379"
EOF
```

## PASO 7: Desplegar Grafana

```bash
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: grafana-datasources
  namespace: sopes3
data:
  datasources.yaml: |
    apiVersion: 1
    datasources:
    - name: Valkey
      type: redis
      url: redis://valkey.sopes3:6379
      access: proxy
      editable: true
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: grafana
  namespace: sopes3
spec:
  replicas: 1
  selector:
    matchLabels:
      app: grafana
  template:
    metadata:
      labels:
        app: grafana
    spec:
      containers:
      - name: grafana
        image: grafana/grafana:10.2.0
        ports:
        - containerPort: 3000
        env:
        - name: GF_SECURITY_ADMIN_PASSWORD
          value: "admin"
        - name: GF_SECURITY_ADMIN_USER
          value: "admin"
        volumeMounts:
        - name: grafana-datasources
          mountPath: /etc/grafana/provisioning/datasources
      volumes:
      - name: grafana-datasources
        configMap:
          name: grafana-datasources
---
apiVersion: v1
kind: Service
metadata:
  name: grafana
  namespace: sopes3
spec:
  selector:
    app: grafana
  ports:
  - port: 3000
    targetPort: 3000
  type: LoadBalancer
EOF
```

---

## ✅ VERIFICAR DESPLIEGUE

```bash
# Ver todos los pods
kubectl get all -n sopes3
kubectl get all -n messaging

# Ver IP de Grafana (esperar 1-2 minutos para que esté listo)
kubectl get svc grafana -n sopes3 -w
```

---

## 📊 ACCEDER A GRAFANA

1. Ejecuta: `kubectl get svc grafana -n sopes3`
2. Copia la IP EXTERNA
3. Abre en navegador: `http://<IP_EXTERNA>:3000`
4. Login: `admin` / `admin`

---

## 🎯 SIGUIENTE: Generar Carga con Locust

**En tu máquina local** (NO en Cloud Shell):

```bash
cd /home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/locust

# Necesitarás la IP del Ingress de Rust API
# Por ahora: http://rust-api.sopes3:8080

locust -f locustfile.py --host=http://rust-api.sopes3:8080
```

Luego accede a: `http://localhost:8089`

Configura:
- Users: 10
- Spawn rate: 1
- Duration: Personalizado

---

## 📝 NOTAS

- ⏳ Los pods tardan 1-2 minutos en estar listos
- 🔍 Ver logs: `kubectl logs -n sopes3 -l app=rust-api`
- 🗑️ Eliminar todo: `kubectl delete namespace sopes3 messaging`
