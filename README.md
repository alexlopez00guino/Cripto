# 🌑 Vantablack (VNB) - The Sovereign Blockchain Protocol

[![Build Status](https://img.shields.io/badge/build-passing-brightgreen)](https://github.com/alexlopez00guino/Cripto/actions)
[![Security](https://img.shields.io/badge/security-verified-blue)](https://github.com/alexlopez00guino/Cripto/security)
[![License](https://img.shields.io/badge/license-MIT-black)](https://github.com/alexlopez00guino/Cripto/blob/main/LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.23+-blue)](https://golang.org)

Vantablack is a high-performance, privacy-focused blockchain protocol designed for enterprise-grade applications. Built with Go for maximum efficiency and security.

## 📖 Whitepaper

For a comprehensive technical overview, read the [Vantablack Whitepaper](WHITEPAPER.md).

### Key Highlights
- **Deflationary Emission**: 210M VNB hard cap
- **Privacy by Design**: UTXO with one-time signatures
- **Resilient Consensus**: DigiShield + MTP for attack resistance
- **Atomic State**: Crash-resistant persistence

## 🚀 Quick Start

### One-Command Setup (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/alexlopez00guino/Cripto/main/setup.sh | bash
```

This will:
- Install all dependencies (Go, Docker)
- Build and install Vantablack binaries
- Initialize the database with genesis block
- Setup systemd service for auto-restart
- Run diagnostics

### Manual Installation

1. **Prerequisites**
   ```bash
   sudo apt update && sudo apt install -y curl wget git build-essential
   # Install Go 1.23+
   wget https://go.dev/dl/go1.23.2.linux-amd64.tar.gz
   sudo tar -C /usr/local -xzf go1.23.2.linux-amd64.tar.gz
   export PATH=$PATH:/usr/local/go/bin
   ```

2. **Clone and Build**
   ```bash
   git clone https://github.com/alexlopez00guino/Cripto.git
   cd Cripto
   go mod download
   go build -ldflags="-s -w" -o bin/vantad ./cmd/vantad
   go build -ldflags="-s -w" -o bin/vanta-wallet ./cmd/vanta-wallet
   go build -ldflags="-s -w" -o bin/vanta-miner ./cmd/vanta-miner
   sudo cp bin/* /usr/local/bin/
   ```

3. **Initialize Database**
   ```bash
   vanta-wallet init-db
   ```

4. **Create Wallet**
   ```bash
   vanta-wallet create
   # Follow prompts to set passphrase and backup mnemonic
   ```

5. **Start Node**
   ```bash
   vantad
   ```

6. **Start Mining**
   ```bash
   vanta-miner http://localhost:8080
   ```

## 📊 Dashboard

Access the web dashboard at `http://localhost:8080` for real-time monitoring.

### CLI Status
```bash
vantad --status
```

## 🏗️ Architecture Deep-Dive

### Core Components

- **vantad**: Main daemon handling P2P networking, consensus, and API
- **vanta-wallet**: HD wallet with AES-256-GCM encryption
- **vanta-miner**: High-performance CPU miner with worker pools
- **vanta-test-stress**: Integrity testing suite

### Consensus Algorithm

Vantablack uses a hybrid consensus:
- **Proof-of-Work**: SHA-256 with DigiShield difficulty adjustment
- **Median Time Past**: Timestamp validation for network synchronization
- **Merkle Proofs**: Efficient transaction verification without full blocks

### Database Layer

- **BadgerDB v4**: Key-value store with ACID transactions
- **Atomic Updates**: WriteBatch ensures consistency across state changes
- **UTXO Model**: Unspent Transaction Output tracking for fast queries

### P2P Network

- **libp2p**: Decentralized networking with DHT-based discovery
- **Gossip Protocol**: Instant block propagation across the mesh
- **NAT Traversal**: uPnP support for seamless connectivity

## 🔌 API Reference

### WebSocket Endpoints

Connect to `ws://localhost:8080/ws` for real-time updates:

```json
{
  "type": "balance",
  "data": {
    "address": "1ABC...",
    "balance": 100.0
  }
}
```

### HTTP Endpoints

- `GET /health`: Health check for load balancers
- `GET /blocks`: Block explorer data
- `GET /status`: Node status and metrics

### CLI Commands

#### Wallet
```bash
vanta-wallet create          # Create new wallet
vanta-wallet balance <addr>  # Check balance
vanta-wallet send <from> <to> <amount>  # Send transaction
vanta-wallet history <addr>  # Transaction history
```

#### Node
```bash
vantad --status              # Show node status
vantad --init-db             # Initialize database
```

#### Miner
```bash
vanta-miner <rpc-url>        # Start mining
```

## ☁️ Oracle Cloud Deployment

### Prerequisites
- Oracle Cloud account with Always Free tier
- Ubuntu 22.04 instance (AMD64 or ARM64)

### Automated Setup
```bash
# On your Oracle instance
curl -fsSL https://raw.githubusercontent.com/alexlopez00guino/Cripto/main/setup.sh | bash
```

### Manual OCI Configuration
```bash
# Configure firewall
./oci-firewall.sh

# Setup Docker monitoring
docker-compose up -d
```

### Scaling
- Use ARM64 instances for cost optimization
- Enable auto-scaling groups for miner pools
- Configure load balancers for API endpoints

## 🧪 Testing

### Stress Test
```bash
vanta-test-stress
```

Tests database integrity under high load, checking for deadlocks and data corruption.

### Unit Tests
```bash
go test ./...
```

## 📦 Distribution

### Binaries
Download pre-built binaries from [Releases](https://github.com/alexlopez00guino/Cripto/releases).

### Docker
```bash
docker run -p 8333:8333 -p 8080:8080 alexlopez00guino/vantablack
```

### Multi-platform Build
```bash
./scripts/build_all.sh
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `go test ./...`
5. Submit a pull request

## � Official Launch Materials

### Genesis Ceremony
Experience the birth of Vantablack with the official ceremony command:

```bash
vantad --ceremony
```

### Documentation
- **[Press Release](PRESS_RELEASE.md)**: Official launch announcement
- **[User Guide](USER_GUIDE.md)**: Comprehensive usage instructions
- **[Roadmap](ROADMAP.md)**: Future development plans
- **[Whitepaper](WHITEPAPER.md)**: Technical specifications

### Launch Date
**May 6, 2026** - The void awakens.

## �📄 License

MIT License - see [LICENSE](LICENSE) for details.

## ⚠️ Disclaimer

Vantablack is experimental software. Use at your own risk. Not intended for production financial transactions without thorough security audit.

---

**Built with ❤️ for the decentralized future**