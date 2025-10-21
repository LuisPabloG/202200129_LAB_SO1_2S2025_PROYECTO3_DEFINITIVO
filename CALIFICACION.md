# INSTRUCCIONES PARA CALIFICACIÓN - PROYECTO 3 SOPES

## Información del Estudiante
- **Carnet**: 202200129
- **Municipio**: Chinautla
- **Cluster GKE**: sopes1 (us-central1-c)
- **Registro Zot**: 34.31.7.251:5000
- **Proyecto GCP**: proyecto-3-475405

---

## LISTA DE VERIFICACIÓN ANTES DE LA CALIFICACIÓN

### ✅ Requisitos Técnicos

- [ ] Cluster Kubernetes está UP y corriendo
- [ ] VM con Zot Registry está encendida (34.31.7.251)
- [ ] Todas las imágenes Docker están en el registry:
  - rust-api:latest
  - grpc-client:latest
  - grpc-server:latest
  - kafka-consumer:latest
  - rabbitmq-consumer:latest
- [ ] Base de datos Valkey está **VACÍA**
- [ ] Repositorio GitHub privado con acceso al auxiliar
- [ ] Documentación técnica en `/proyecto3/TECNICO.md`

---

## PROCEDIMIENTO DE CALIFICACIÓN EN VIVO

### 1. Verificar Conexión a Cluster (5 min)

**En Google Cloud Shell, ejecutar:**

```bash
# Ver todos los recursos en namespace sopes3
kubectl get all -n sopes3

# Ver todos los recursos en namespace messaging
kubectl get all -n messaging

# Ver ingress
kubectl get ingress -n sopes3

# Ver namespaces
kubectl get namespaces
```

**Resultado esperado:**
- Pods con estado `Running`: rust-api, grpc-client, grpc-server, kafka-consumer, rabbitmq-consumer, valkey, grafana
- Services expostos: rust-api, grpc-server, valkey, grafana
- Ingress configurado
- 2 namespaces: sopes3 (principal), messaging (brokers)

---

### 2. Verificar Imágenes en Zot (5 min)

**En el navegador:**
- Ir a: http://34.31.7.251:5000/
- Debe mostrar las 5 imágenes:
  1. rust-api
  2. grpc-client
  3. grpc-server
  4. kafka-consumer
  5. rabbitmq-consumer

---

### 3. Verificar Dashboard Grafana (5 min)

**En el navegador:**

```bash
# Obtener IP de Grafana desde terminal
kubectl get svc grafana -n sopes3
```

- Acceder a: `http://<GRAFANA_IP>:3000`
- Credenciales: admin / admin
- Debe haber un dashboard llamado "Weather Tweets Dashboard - Chinautla"
- Dashboard debe estar **VACÍO** (sin datos)

---

### 4. Generar Carga con Locust (10 min)

**En tu máquina local:**

```bash
cd /home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/locust

# Obtener IP del Ingress desde Cloud Shell
kubectl get ingress -n sopes3 -w

# Ejecutar Locust
locust -f locustfile.py --host=http://<INGRESS_IP>

# O si usas localhost:
locust -f locustfile.py --host=http://localhost
```

**Acceder a:** http://localhost:8089

**Configuración Locust:**
- Number of users: 10
- Spawn rate: 1 user/s
- Duration: 5 minutos (300 segundos)

---

### 5. Observar Datos en Grafana (5 min)

**Mientras Locust está ejecutándose:**

- Refrescar el dashboard de Grafana cada 10-15 segundos
- Debe ver las barras creciendo para:
  - Sunny
  - Cloudy
  - Rainy
  - Foggy
- Todos los tweets son de Chinautla

---

### 6. Responder Preguntas Técnicas (10 min)

El auxiliar podría hacer preguntas como:

**Sobre Kafka vs RabbitMQ:**
- ¿Cuál es la diferencia entre Kafka y RabbitMQ?
- ¿Por qué se eligió usar ambos en el proyecto?
- ¿Cuál tiene mejor rendimiento en este caso?

**Sobre Valkey:**
- ¿Cuál es la ventaja de tener 2 réplicas?
- ¿Cómo se garantiza persistencia?
- ¿Qué datos almacena Valkey?

**Sobre gRPC vs HTTP:**
- ¿Por qué gRPC en lugar de solo HTTP?
- ¿Cuáles son los beneficios de gRPC?
- ¿Cómo se comunican Rust y Go?

**Sobre HPA:**
- ¿Cómo funciona el HPA que configuraste?
- ¿Cuál es el trigger?
- ¿Cuántas réplicas máximas se crean?

**Sobre el Sistema Distribuido:**
- ¿Cómo fluyen los datos desde Locust hasta Valkey?
- ¿Qué sucede si un componente falla?
- ¿Cómo escala el sistema?

---

## PUNTOS CLAVE A DEMOSTRAR

### 1. Arquitectura General ✓
- Sistema completo funcionando en GKE
- Todos los componentes desplegados
- Namespaces organizados

### 2. Servicios Rust y Go ✓
- API Rust recibe peticiones
- gRPC Server publica a ambos brokers
- Consumidores leen mensajes

### 3. Message Brokers ✓
- Kafka y RabbitMQ funcionando
- Ambos reciben mensajes
- Ambos se pueden escalar

### 4. Almacenamiento ✓
- Valkey con 2 réplicas
- Datos persisten
- Datos expiran después de 24h

### 5. Visualización ✓
- Grafana muestra datos en tiempo real
- Dashboard específico para Chinautla
- Gráfico de barras de condiciones climáticas

### 6. HPA ✓
- Rust API escala entre 1-3 réplicas
- Trigger: CPU > 30%
- Se puede ver scaling durante carga

---

## DOCUMENTACIÓN REQUERIDA

Debe estar en: `/home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/TECNICO.md`

Incluir:

1. **Arquitectura General**
   - Diagrama de flujo (text-based o referencia)
   - Descripción de cada componente
   - Explicación de comunicación entre servicios

2. **Deployments Explicados**
   - Rust API: Quién lo construye, cómo se escala
   - gRPC Services: Cómo se comunican
   - Consumidores: Cómo procesan mensajes
   - Valkey: Estructura de datos
   - Grafana: Dashboard configurado

3. **Instrucciones de Despliegue**
   - Paso a paso para reproducir
   - Comandos exactos
   - Verificaciones

4. **Análisis Comparativo**
   - Kafka vs RabbitMQ: ventajas/desventajas
   - HTTP vs gRPC: diferencias en este proyecto
   - Impacto de réplicas en Valkey

5. **Proceso de Desarrollo**
   - Retos encontrados y soluciones
   - Decisiones de diseño
   - Lecciones aprendidas

---

## COMANDOS ÚTILES DURANTE CALIFICACIÓN

```bash
# Ver logs de un pod
kubectl logs -f pod-name -n sopes3

# Ver eventos del cluster
kubectl get events -n sopes3

# Escalar manualmente
kubectl scale deployment rust-api -n sopes3 --replicas=3

# Describir un pod
kubectl describe pod pod-name -n sopes3

# Ver estado de HPA
kubectl get hpa -n sopes3

# Monitorear uso de recursos
kubectl top nodes
kubectl top pods -n sopes3
```

---

## ESTRUCTURA DE ARCHIVOS EN GITHUB

```
proyecto3/
├── README.md                    # Inicio rápido
├── TECNICO.md                   # Documentación completa
├── build-local.sh               # Script de construcción
├── deploy.sh                    # Script de despliegue
├── rust-api/
│   ├── Cargo.toml
│   ├── src/main.rs
│   ├── Dockerfile
│   └── build.rs
├── go-services/
│   ├── grpc-client/
│   ├── grpc-server/
│   ├── kafka-consumer/
│   └── rabbitmq-consumer/
├── kubernetes/
│   ├── rust-api.yaml
│   ├── grpc-services.yaml
│   ├── message-brokers.yaml
│   ├── consumers.yaml
│   ├── valkey.yaml
│   ├── grafana.yaml
│   ├── ingress.yaml
│   └── grafana-dashboard.yaml
├── locust/
│   └── locustfile.py
└── proto/
    └── weather.proto
```

---

## NOTA IMPORTANTE

⚠️ **NO DEJES DATOS EN VALKEY ANTES DE LA CALIFICACIÓN**

Para limpiar:
```bash
kubectl delete pvc valkey-pvc -n sopes3
kubectl delete pod -l app=valkey -n sopes3
```

---

## CONTACTO Y SUGERENCIAS

- Auxiliar: [Nombre del auxiliar]
- GitHub: [Tu repositorio privado]
- Preguntas: Consultar documentación en TECNICO.md
