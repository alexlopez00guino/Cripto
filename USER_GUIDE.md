# 📚 Guía de Uso de Vantablack (VNB)

Bienvenido a Vantablack, el protocolo de blockchain soberano. Esta guía te llevará desde la instalación hasta operaciones avanzadas en menos de 10 minutos.

## 🚀 Instalación Rápida

### Opción 1: Setup Automático (Recomendado)
```bash
curl -fsSL https://raw.githubusercontent.com/alexlopez00guino/Cripto/main/setup.sh | bash
```
Esto instala todo automáticamente, incluyendo hardening de seguridad.

### Opción 2: Manual
```bash
git clone https://github.com/alexlopez00guino/Cripto.git
cd Cripto
go mod download
go build -ldflags="-s -w" -o bin/vantad ./cmd/vantad
go build -ldflags="-s -w" -o bin/vanta-wallet ./cmd/vanta-wallet
go build -ldflags="-s -w" -o bin/vanta-miner ./cmd/vanta-miner
sudo cp bin/* /usr/local/bin/
```

## 🏠 Primeros Pasos

### 1. Iniciar el Nodo
```bash
vantad
```
El nodo se ejecutará en segundo plano y comenzará a sincronizar con la red.

### 2. Verificar Estado
```bash
vantad --status
```
Muestra uptime, peers conectados, transacciones en mempool.

### 3. Diagnóstico del Sistema
```bash
vantad --doctor
```
Ejecuta Vanta-Doctor para verificar RAM, swap, puertos y conectividad.

## 💰 Gestión de Wallet

### Crear Nueva Wallet
```bash
vanta-wallet create
```
- Ingresa una passphrase segura
- Guarda el mnemonic de 12 palabras en un lugar seguro
- La wallet se guarda en `wallet.dat` encriptada

### Verificar Balance
```bash
vanta-wallet balance <dirección>
```
Ejemplo:
```bash
vanta-wallet balance 1ABC123...
```

### Enviar Transacciones
```bash
vanta-wallet send <de> <a> <cantidad>
```
Ejemplo:
```bash
vanta-wallet send 1ABC123... 1DEF456... 10.5
```

### Historial de Transacciones
```bash
vanta-wallet history <dirección>
```

### Inicializar Base de Datos
```bash
vanta-wallet init-db
```
Crea una base de datos limpia y optimizada.

## ⛏️ Minería

### Iniciar Minero
```bash
vanta-miner http://localhost:8080
```
- Se conecta al nodo local
- Muestra hashrate, nonces, dificultad en tiempo real
- Reinicia automáticamente si hay fallos

### Minería en Background
```bash
nohup vanta-miner http://localhost:8080 &
```

## 🌐 Dashboard Web

### Acceder al Dashboard
Abre `http://localhost:8080` en tu navegador.

### WebSocket API
Conecta a `ws://localhost:8080/ws` para actualizaciones en tiempo real:
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    console.log('Update:', data);
};
```

### Endpoints REST
- `GET /health`: Health check
- `GET /status`: Estado del nodo
- `GET /blocks`: Lista de bloques

## 🔧 Configuración Avanzada

### Flags del Nodo
```bash
vantad --network mainnet --log-level debug
```
- `--network`: mainnet (default) o testnet
- `--log-level`: debug, info, warn, error

### Configuración de Red
- Puerto P2P: 8333
- Puerto RPC: 18333
- Puerto HTTP/WebSocket: 8080

### Firewall (Oracle Cloud)
Ejecuta `./oci-firewall.sh` para configurar reglas de seguridad.

## 🧪 Testing y Troubleshooting

### Stress Test
```bash
vanta-test-stress
```
Verifica integridad de base de datos bajo carga.

### Logs
Los logs se guardan en `~/.vantablack/logs/`. Para debug:
```bash
vantad --log-level debug
```

### Problemas Comunes

#### "Connection refused"
- Verifica que el nodo esté ejecutándose: `ps aux | grep vantad`
- Comprueba puertos: `netstat -tlnp | grep 8080`

#### "Invalid address"
- Las direcciones deben tener checksum válido
- Usa `vanta-wallet balance <address>` para validar

#### Minero no encuentra bloques
- Verifica conexión al nodo
- Comprueba hashrate (debe ser > 0)

## ☁️ Despliegue en Oracle Cloud

### Instancia Recomendada
- Ubuntu 22.04
- 2GB RAM (con swap de 4GB)
- ARM64 para Always Free

### Setup en OCI
```bash
# En tu instancia Oracle
curl -fsSL https://raw.githubusercontent.com/alexlopez00guino/Cripto/main/setup.sh | bash
```

### Configuración de Firewall
```bash
./oci-firewall.sh
```

### Monitoreo con Docker
```bash
docker-compose up -d
```
Incluye Prometheus y Grafana para métricas.

## 🔒 Seguridad

### Mejores Prácticas
- Nunca compartas tu mnemonic
- Usa passphrases fuertes
- Mantén backups offline
- Actualiza regularmente

### Hardening Aplicado
- Usuario dedicado `vanta`
- SSH con llaves únicamente
- Swap de 4GB para estabilidad
- Systemd auto-restart

## 📊 Métricas de Rendimiento

### Nodo
- Sincronización: ~1 hora para mainnet
- RAM: 200-500MB
- CPU: Bajo uso continuo

### Minero
- Hashrate: Depende del CPU (100-1000 H/s típico)
- Eficiencia: Optimizado para ARM64

### Wallet
- Respuesta: <1 segundo para operaciones locales
- Encriptación: AES-256-GCM

## 🆘 Soporte

### Comunidad
- **Discord:** [Vantablack Community](https://discord.gg/vantablack)
- **GitHub Issues:** Reporta bugs en el repositorio
- **Twitter:** [@VantablackVNB](https://twitter.com/VantablackVNB)

### Documentación
- **README:** [Guía completa](README.md)
- **Whitepaper:** [Especificaciones técnicas](WHITEPAPER.md)
- **API Docs:** En desarrollo

## 🎯 Próximos Pasos

1. **Explora la red:** Envía tu primera transacción
2. **Configura mining:** Contribuye a la seguridad de la red
3. **Únete a la comunidad:** Comparte feedback y sugerencias
4. **Mantente actualizado:** Sigue el roadmap para nuevas features

---

¡Felicidades! Ahora eres parte del ecosistema Vantablack. El vacío te espera. 🌑