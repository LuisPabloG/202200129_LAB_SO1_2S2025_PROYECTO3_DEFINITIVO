# 📋 RESUMEN VISUAL - QUÉ ESTÁ LISTO

```
┌─────────────────────────────────────────────────────────────┐
│         PROYECTO 3 SOPES - ESTADO DE COMPILACIÓN           │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ✅ COMPILADO LOCALMENTE:                                  │
│  ├─ Rust API                    (91.6 MB)                  │
│  ├─ gRPC Server                 (24.8 MB)                  │
│  ├─ gRPC Client                 (10.8 MB)                  │
│  ├─ Kafka Consumer              (17.6 MB)                  │
│  └─ RabbitMQ Consumer           (15.6 MB)                  │
│                                                             │
│  ✅ ARCHIVOS CREADOS:                                      │
│  ├─ Dockerfiles (todos)                                    │
│  ├─ YAMLs de Kubernetes (listos)                          │
│  ├─ Script Locust (listo)                                  │
│  └─ Documentación (lista)                                  │
│                                                             │
│  ✅ REGISTRY ZOT:                                          │
│  └─ 34.31.7.251:5000 (imágenes listas para descargar)     │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│            PRÓXIMO PASO: DESPLEGAR EN GKE                   │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  1. Abre Google Cloud Shell                                │
│                                                             │
│  2. Copia y pega TODOS los comandos de:                    │
│     /home/luis-pablo-garcia/Escritorio/                   │
│     PROYECTO-SISTEMAS-OPERATIVOS/proyecto3/               │
│     QUICK_DEPLOY.md                                        │
│                                                             │
│  3. Espera 2-3 minutos a que los pods estén listos        │
│                                                             │
│  4. Obtén IP de Grafana:                                   │
│     kubectl get svc grafana -n sopes3                      │
│                                                             │
│  5. Accede a Grafana:                                      │
│     http://<EXTERNAL-IP>:3000                              │
│     Usuario: admin                                         │
│     Contraseña: admin                                      │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│          DESPLIEGUE ESPERADO EN KUBERNETES                  │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  NAMESPACE: sopes3                                         │
│  ├─ Deployment: rust-api (1-3 réplicas, HPA)             │
│  ├─ Deployment: grpc-server (1 réplica)                   │
│  ├─ Deployment: grpc-client (1 réplica)                   │
│  ├─ Deployment: kafka-consumer (1 réplica)                │
│  ├─ Deployment: rabbitmq-consumer (1 réplica)            │
│  ├─ Deployment: valkey (1 réplica, persistencia)         │
│  ├─ Deployment: grafana (1 réplica)                       │
│  └─ Services + Ingress                                    │
│                                                             │
│  NAMESPACE: messaging                                      │
│  ├─ Deployment: zookeeper (1 réplica)                    │
│  ├─ Deployment: kafka (1 réplica)                        │
│  └─ Deployment: rabbitmq (1 réplica)                     │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│            GENERAR CARGA CON LOCUST                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  CUANDO GRAFANA ESTÉ LISTO, en tu PC local:               │
│                                                             │
│  $ cd proyecto3/locust                                    │
│  $ pip install locust                                     │
│  $ locust -f locustfile.py \\                             │
│      --host=http://rust-api.sopes3:8080                  │
│                                                             │
│  Luego accede a: http://localhost:8089                    │
│                                                             │
│  Configura:                                                │
│  • Users: 10                                              │
│  • Spawn rate: 1 user/sec                                 │
│  • Duration: 5-10 minutos                                 │
│                                                             │
│  📊 Verás los datos en Grafana en TIEMPO REAL             │
│                                                             │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│        VERIFICAR ESTADO DE LOS PODS                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  # Ver todos los pods en sopes3                           │
│  kubectl get pods -n sopes3                               │
│                                                             │
│  # Ver todos los pods en messaging                        │
│  kubectl get pods -n messaging                            │
│                                                             │
│  # Ver logs de un componente específico                   │
│  kubectl logs -n sopes3 -l app=rust-api --tail=50        │
│  kubectl logs -n sopes3 -l app=kafka-consumer --tail=50  │
│  kubectl logs -n sopes3 -l app=rabbitmq-consumer --tail=50
│                                                             │
│  # Ver servicios y su IP externa                          │
│  kubectl get svc -n sopes3                                │
│  kubectl get svc -n messaging                             │
│                                                             │
└─────────────────────────────────────────────────────────────┘

FLUJO DE DATOS ESPERADO:
═════════════════════════

Locust (carga)
    ↓
Rust API (8080) 
    ↓
gRPC Server (50051)
    ├→ Kafka (9092) → Kafka Consumer → Valkey (6379)
    │                                        ↓
    └→ RabbitMQ (5672) → RabbitMQ Consumer → Grafana (3000)


DATOS EN VALKEY (Redis):
═════════════════════════

weather:sunny           ← contador
weather:cloudy          ← contador
weather:rainy           ← contador
weather:foggy           ← contador
tweet:<timestamp>:...   ← tweet completo


DASHBOARD GRAFANA:
════════════════════

┌────────────────────────────────────────┐
│  Total de Reportes por Clima           │
├────────────────────────────────────────┤
│                                        │
│  Sunny    ████████░░░░░░░░  45        │
│  Cloudy   ██████░░░░░░░░░░░░  30      │
│  Rainy    █████░░░░░░░░░░░░░░  25     │
│  Foggy    ████░░░░░░░░░░░░░░░░  20    │
│                                        │
│  Municipio: Chinautla                 │
│  Total: 120 tweets                    │
│                                        │
└────────────────────────────────────────┘
```

---

## 🎯 CHECKLIST FINAL ANTES DE CALIFICACIÓN

### ⬜ En tu máquina local:
- [ ] Código compilado y archivos en GitHub
- [ ] README y documentación técnica
- [ ] Locust configurado pero NO ejecutado

### ⬜ En Google Cloud Shell:
- [ ] Cluster sopes1 funcionando
- [ ] Todos los namespaces creados
- [ ] Todos los pods en estado "Running"
- [ ] Terminal lista para ejecutar comandos

### ⬜ En navegador:
- [ ] Pestaña 1: Zot Registry (34.31.7.251:5000)
- [ ] Pestaña 2: GitHub con código y documentación
- [ ] Pestaña 3: Grafana dashboard (vacío inicialmente)
- [ ] Pestaña 4: GitHub colaboradores (auxiliar)

### ⬜ En escritorio:
- [ ] Locust abierto (pero no corriendo)
- [ ] Terminal cloud shell lista

---

## ⚡ ÚLTIMA COSA IMPORTANTE

**NO ejecutes Locust ni dejes datos en Valkey ANTES de la calificación presencial.**

El auxiliar pedirá:
1. Ver el cluster vacio con pods listos
2. Ver Grafana sin datos
3. Ejecutar Locust en vivo DURANTE la calificación
4. Ver datos en Grafana en TIEMPO REAL

Esto demuestra que todo funciona correctamente. 🎯

---

**¿Listo?** → Ve a QUICK_DEPLOY.md y comienza 🚀
