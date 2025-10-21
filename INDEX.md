# 📚 ÍNDICE DEL PROYECTO 3 SOPES

## 🎯 EMPEZAR AQUÍ

### 1️⃣ **Para entender el proyecto**
   - Leer: [`RESUMEN_VISUAL.md`](RESUMEN_VISUAL.md) - Visual con ASCIIart
   - Leer: [`GUIA_COMPLETA.md`](GUIA_COMPLETA.md) - Guía paso a paso

### 2️⃣ **Para desplegar en GKE**
   - Leer: [`COPIAR_CLOUD_SHELL.md`](COPIAR_CLOUD_SHELL.md) - Copiar y pegar en Cloud Shell
   - Alternativa: [`QUICK_DEPLOY.md`](QUICK_DEPLOY.md) - Versión más compacta

### 3️⃣ **Para generar datos**
   - Ejecutar Locust: `cd locust && locust -f locustfile.py`

---

## 📂 ESTRUCTURA DE CARPETAS

```
proyecto3/
├── 📁 rust-api/              # API REST en Rust
│   ├── src/main.rs          # Código principal
│   ├── Cargo.toml           # Dependencias
│   ├── build.rs             # Script de construcción
│   └── Dockerfile           # Imagen Docker
│
├── 📁 go-services/          # Servicios en Go
│   ├── 📁 grpc-client/      # Cliente gRPC
│   ├── 📁 grpc-server/      # Servidor gRPC + Writers
│   ├── 📁 kafka-consumer/   # Consumidor Kafka
│   └── 📁 rabbitmq-consumer/# Consumidor RabbitMQ
│
├── 📁 kubernetes/           # Manifiestos K8s
│   ├── rust-api.yaml
│   ├── grpc-services.yaml
│   ├── message-brokers.yaml
│   ├── consumers.yaml
│   ├── valkey.yaml
│   ├── ingress.yaml
│   └── grafana.yaml
│
├── 📁 locust/              # Generador de carga
│   └── locustfile.py       # Script de Locust
│
├── 📁 proto/               # Definiciones Protocol Buffer
│   └── weather.proto       # Estructura de datos
│
├── 📄 COPIAR_CLOUD_SHELL.md    # ⭐ Copiar a Cloud Shell
├── 📄 QUICK_DEPLOY.md          # Despliegue rápido
├── 📄 GUIA_COMPLETA.md         # Guía paso a paso
├── 📄 RESUMEN_VISUAL.md        # Visual con ejemplos
├── 📄 README.md                # Documentación general
├── 📄 CALIFICACION.md          # Preparación para evaluación
├── 📄 TECNICO.md               # Documentación técnica
│
├── 🔧 build-advanced.sh    # Script avanzado de compilación
├── 🔧 build-and-push.sh    # Construcción e instalación
├── 🔧 deploy.sh            # Despliegue en K8s
└── 📋 INDEX.md             # Este archivo
```

---

## 📖 ARCHIVOS DE DOCUMENTACIÓN

| Archivo | Propósito | Cuándo leer |
|---------|-----------|-----------|
| `INDEX.md` | Mapa del proyecto | Ahora |
| `RESUMEN_VISUAL.md` | Resumen con ASCII art | Para entender visualmente |
| `GUIA_COMPLETA.md` | Guía completa detallada | Para saber qué falta |
| `COPIAR_CLOUD_SHELL.md` | Comandos para Cloud Shell | Para desplegar |
| `QUICK_DEPLOY.md` | Deploy rápido | Alternativa a COPIAR_CLOUD_SHELL |
| `README.md` | Documentación general | Para referencia |
| `TECNICO.md` | Detalles técnicos | Para documentación final |
| `CALIFICACION.md` | Preparación presencial | 1 día antes de evaluación |

---

## 🐳 IMÁGENES DOCKER COMPILADAS

```
✅ 34.31.7.251:5000/rust-api:latest              (91.6 MB)
✅ 34.31.7.251:5000/grpc-server:latest           (24.8 MB)
✅ 34.31.7.251:5000/grpc-client:latest           (10.8 MB)
✅ 34.31.7.251:5000/kafka-consumer:latest        (17.6 MB)
✅ 34.31.7.251:5000/rabbitmq-consumer:latest     (15.6 MB)
```

Todas en el registro: `34.31.7.251:5000`

---

## 🚀 FLUJO RÁPIDO

1. **Lee** [`RESUMEN_VISUAL.md`](RESUMEN_VISUAL.md)
2. **Copia** comandos de [`COPIAR_CLOUD_SHELL.md`](COPIAR_CLOUD_SHELL.md)
3. **Pega** en Google Cloud Shell
4. **Espera** 2-3 minutos
5. **Abre** Grafana en navegador
6. **Ejecuta** Locust en tu PC
7. **Observa** datos en Grafana en tiempo real
8. **Documenta** resultados

---

## ⚙️ CONFIGURACIÓN DEL PROYECTO

### Información del Carnet
- **Carnet**: 202200129
- **Último dígito**: 9
- **Municipio asignado**: **Chinautla**

### Infrastructure GCP
- **Proyecto**: proyecto-3-475405
- **Cluster GKE**: sopes1 (us-central1-c)
- **VM Zot**: 34.31.7.251:5000
- **Namespaces**: sopes3, messaging

### Puertos
- Rust API: 8080
- gRPC: 50051
- Kafka: 9092
- RabbitMQ: 5672 (AMQP), 15672 (Management)
- Valkey: 6379
- Grafana: 3000
- Zookeeper: 2181

---

## 🔑 CREDENCIALES

| Componente | Usuario | Contraseña |
|-----------|---------|-----------|
| RabbitMQ | guest | guest |
| Grafana | admin | admin |
| Zot | - | - (localhost) |

---

## ✅ CHECKLIST PRE-DESPLIEGUE

- [ ] Cluster GKE corriendo
- [ ] VM Zot accesible
- [ ] Cloud Shell conectado al cluster
- [ ] Docker corriendo en máquina local
- [ ] Go y Rust instalados
- [ ] Imágenes compiladas

---

## ✅ CHECKLIST PRE-CALIFICACIÓN

- [ ] Todos los pods en estado "Running"
- [ ] Grafana accesible pero SIN datos
- [ ] Valkey vacío
- [ ] Locust compilado pero NOT ejecutado
- [ ] GitHub con código y documentación
- [ ] Zot Registry accesible

---

## 🆘 PROBLEMAS COMUNES

### ❌ ImagePullBackOff
**Causa**: El Zot no está accesible  
**Solución**: Verificar que 34.31.7.251 esté correcto y que la VM esté encendida

### ❌ Pendiente (status Pending)
**Causa**: Recursos insuficientes o volúmenes no disponibles  
**Solución**: Describir el pod con `kubectl describe pod <nombre> -n sopes3`

### ❌ Valkey con datos antes de evaluación
**Causa**: Ejecutaste Locust antes  
**Solución**: Eliminar pod: `kubectl delete pod -l app=valkey -n sopes3`

### ❌ No puedo conectar a Grafana
**Causa**: El LoadBalancer aún no tiene IP  
**Solución**: Esperar 2-3 minutos más

---

## 📊 MÉTRICAS ESPERADAS EN GRAFANA

Cuando ejecutes Locust, deberías ver:

```
weather:sunny      ████████░ ~40%
weather:cloudy     ██████░░░ ~30%
weather:rainy      █████░░░░ ~20%
weather:foggy      ████░░░░░ ~10%

Total tweets: 100-10000 (depende de la duración de Locust)
Municipio: Chinautla (100% de los tweets)
```

---

## 📞 REFERENCIA RÁPIDA

```bash
# Ver pods
kubectl get pods -n sopes3
kubectl get pods -n messaging

# Ver servicios
kubectl get svc -n sopes3

# Ver logs
kubectl logs -n sopes3 -l app=rust-api
kubectl logs -n sopes3 -l app=kafka-consumer

# Ver IP de Grafana
kubectl get svc grafana -n sopes3

# Eliminar namespace (reset)
kubectl delete namespace sopes3 messaging
```

---

## 🎓 COMPONENTES DEL PROYECTO

### Tecnologías Implementadas
- ✅ **Lenguajes**: Rust, Go, Python
- ✅ **Orquestación**: Kubernetes (GKE)
- ✅ **Message Brokers**: Kafka, RabbitMQ
- ✅ **Base de datos**: Valkey (Redis)
- ✅ **Visualización**: Grafana
- ✅ **Registry**: Zot (privado)
- ✅ **Generador de carga**: Locust
- ✅ **API**: gRPC + REST HTTP

### Arquitectura de Microservicios
```
Locust → Rust API → gRPC Server → [Kafka, RabbitMQ]
                                    ↓
                              [Consumidores] → Valkey ← Grafana
```

---

## 🎯 PRÓXIMO PASO

👉 **Lee**: [`COPIAR_CLOUD_SHELL.md`](COPIAR_CLOUD_SHELL.md)

Allí encontrarás los comandos exactos para copiar a Cloud Shell 🚀

---

**Última actualización**: 21 de octubre de 2025  
**Estado**: ✅ Proyecto completo y listo para desplegar
