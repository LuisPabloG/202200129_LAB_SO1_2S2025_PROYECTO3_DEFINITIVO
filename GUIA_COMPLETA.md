# 🎯 PROYECTO 3 SOPES - GUÍA COMPLETA

## 👤 Información
- **Carnet**: 202200129
- **Municipio**: Chinautla (último dígito: 9)
- **Registro Zot**: 34.31.7.251:5000
- **Cluster**: sopes1 (us-central1-c)
- **Proyecto GCP**: proyecto-3-475405

---

## ✅ LO QUE YA ESTÁ HECHO (En tu máquina local)

### 1. ✅ Código compilado
- **Rust API**: `34.31.7.251:5000/rust-api:latest` ✓
- **gRPC Server**: `34.31.7.251:5000/grpc-server:latest` ✓
- **gRPC Client**: `34.31.7.251:5000/grpc-client:latest` ✓
- **Kafka Consumer**: `34.31.7.251:5000/kafka-consumer:latest` ✓
- **RabbitMQ Consumer**: `34.31.7.251:5000/rabbitmq-consumer:latest` ✓

### 2. ✅ Archivos creados
```
proyecto3/
├── rust-api/              ✓ Compilado
├── go-services/           ✓ Compilado
│   ├── grpc-client/      ✓
│   ├── grpc-server/      ✓
│   ├── kafka-consumer/   ✓
│   └── rabbitmq-consumer/✓
├── kubernetes/            ✓ YAMLs listos
├── locust/               ✓ Script listo
├── proto/                ✓ Definiciones
├── README.md             ✓
├── QUICK_DEPLOY.md       ✓ ← ÚSALO PARA CLOUD SHELL
└── build-advanced.sh     ✓
```

---

## 🚀 SIGUIENTE: DESPLEGAR EN GKE

### En tu Google Cloud Shell, copia y pega esto:

```bash
# 1. Crear namespaces
kubectl create namespace sopes3
kubectl create namespace messaging

# 2. Copiar y pegar el contenido de QUICK_DEPLOY.md en Cloud Shell
# Abre el archivo: /home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/QUICK_DEPLOY.md
# Copia TODOS los comandos kubectl apply en orden
```

---

## 📊 DESPUÉS DE DESPLEGAR: Ver Grafana

```bash
# En Cloud Shell
kubectl get svc grafana -n sopes3

# Copiar EXTERNAL-IP
# Abrir en navegador: http://<EXTERNAL-IP>:3000
# Usuario: admin
# Contraseña: admin
```

---

## 💻 GENERAR CARGA CON LOCUST (En tu máquina local)

```bash
# 1. Instalar locust
pip install locust

# 2. Ir a la carpeta
cd /home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/locust

# 3. Ejecutar (necesitarás la IP del Ingress o usar el nombre del servicio)
locust -f locustfile.py --host=http://rust-api.sopes3:8080

# 4. Abrir navegador: http://localhost:8089
# Configurar:
# - Users: 10
# - Spawn rate: 1 user/sec
# - Duration: 5-10 minutos

# Mientras se ejecuta, verás datos en Grafana en tiempo real ✓
```

---

## 🔍 VERIFICAR ESTADO DE PODS

```bash
# Ver pods en sopes3
kubectl get pods -n sopes3

# Ver pods en messaging
kubectl get pods -n messaging

# Ver logs de un pod específico
kubectl logs -n sopes3 -l app=rust-api --tail=50
kubectl logs -n sopes3 -l app=kafka-consumer --tail=50
kubectl logs -n sopes3 -l app=rabbitmq-consumer --tail=50

# Ver servicios
kubectl get svc -n sopes3
kubectl get svc -n messaging
```

---

## 📈 DASHBOARD GRAFANA ESPERADO

Deberías ver:
- **Gráficas de clima**: sunny, cloudy, rainy, foggy (en tiempo real)
- **Total de reportes**: Conteo de tweets procesados
- **Municipio**: Chinautla (todos tus tweets)

---

## ⚠️ IMPORTANTE PARA LA CALIFICACIÓN

### Requisitos presenciales:
1. ✓ Cluster GKE levantado y funcionando
2. ✓ VM Zot encendida (34.31.7.251)
3. ✓ Terminal conectada a cluster (`kubectl get all`)
4. ✓ Navegador con pestañas abiertas:
   - Zot Registry (34.31.7.251:5000)
   - GitHub con código
   - Grafana dashboard
5. ✓ Locust listo pero NO ejecutado aún (se pedirá en evaluación)
6. ✓ Base de datos Valkey VACÍA (para demostración en vivo)

### NO hagas esto antes de la calificación:
- ❌ NO ejecutar Locust antes de la evaluación
- ❌ NO dejar datos en Valkey
- ❌ NO modificar el HPA (lo pedirán en vivo)

---

## 🐛 TROUBLESHOOTING

### Las imágenes no se descargan del registro
```bash
# Verificar que el registry es accesible
curl -k https://34.31.7.251:5000/v2/

# Si falla, el Zot podría no estar corriendo
# En una terminal de GCP, acceder a la VM:
gcloud compute ssh zot-vm --zone=us-central1-c

# Verificar Zot está corriendo:
docker ps | grep zot
```

### Los pods están en `ImagePullBackOff`
```bash
# Describir el pod para ver el error
kubectl describe pod <pod-name> -n sopes3

# Probable causa: El Zot no está accesible
# Solución: Asegurate que la IP 34.31.7.251 esté correcta
```

### Valkey está vacío
```bash
# Verificar que los consumidores estén corriendo
kubectl get pods -n sopes3 -l app=kafka-consumer
kubectl get pods -n sopes3 -l app=rabbitmq-consumer

# Ver logs
kubectl logs -n sopes3 -l app=kafka-consumer
```

### Locust no puede conectar a Rust API
```bash
# Verificar que el servicio está accesible
kubectl exec -it -n sopes3 <any-pod> -- curl http://rust-api:8080/health

# Si falla, revisar que el pod de rust-api está running
kubectl get pods -n sopes3 -l app=rust-api
```

---

## 📝 PRÓXIMOS PASOS EN ORDEN

1. ✅ **Copiar comandos a Cloud Shell** → Desplegar todo
2. ⏳ **Esperar 2-3 minutos** → Todos los pods listos
3. ⏳ **Obtener IP de Grafana** → Ver dashboard vacío
4. ⏳ **Ejecutar Locust** → Generar carga
5. ⏳ **Ver datos en Grafana** → En tiempo real
6. ⏳ **Preparar documentación técnica** → Para entrega

---

## 🎯 ARCHIVO CLAVE PARA CLOUD SHELL

**Lee y copia TODO de este archivo:**
```
/home/luis-pablo-garcia/Escritorio/PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/QUICK_DEPLOY.md
```

---

## ✨ RESUMEN RÁPIDO

| Paso | Acción | Dónde | Comando |
|------|--------|-------|---------|
| 1 | Desplegar | Cloud Shell | Copiar QUICK_DEPLOY.md |
| 2 | Obtener IP Grafana | Cloud Shell | `kubectl get svc grafana -n sopes3` |
| 3 | Acceder Grafana | Navegador | `http://<IP>:3000` |
| 4 | Ejecutar Locust | Tu PC | `locust -f locustfile.py` |
| 5 | Ver datos | Grafana | F5 para refrescar |

---

**¿Listo para desplegar?** → Abre QUICK_DEPLOY.md y copia todo a Cloud Shell 🚀
