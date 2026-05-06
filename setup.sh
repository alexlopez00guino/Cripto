#!/bin/bash

# Vantablack Genesis Setup Script
# Zero-Friction Installation for Vantablack (VNB)

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🌑 Vantablack Genesis Setup${NC}"
echo "================================"

# Detect OS
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    if command -v apt-get >/dev/null 2>&1; then
        OS="ubuntu"
        PACKAGE_MANAGER="apt-get"
    else
        echo -e "${RED}Unsupported Linux distribution. Only Ubuntu/Debian supported.${NC}"
        exit 1
    fi
else
    echo -e "${RED}Unsupported OS. Only Linux (Ubuntu/Debian) supported.${NC}"
    exit 1
fi

echo -e "${GREEN}Detected OS: $OS${NC}"

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   echo -e "${YELLOW}Running as root. Creating vanta user for security...${NC}"
   # Create vanta user
   if ! id -u vanta >/dev/null 2>&1; then
       sudo useradd -r -s /bin/false vanta
       sudo mkdir -p /home/vanta
       sudo chown vanta:vanta /home/vanta
   fi
   echo -e "${GREEN}Vanta user created. Please re-run this script as vanta user.${NC}"
   echo -e "${YELLOW}su - vanta${NC}"
   exit 0
fi

# Verify we're running as vanta or regular user
if [[ $USER != "vanta" ]]; then
    echo -e "${YELLOW}Warning: Not running as vanta user. Continuing as $USER...${NC}"
fi

# Update system
echo -e "${YELLOW}Updating system packages...${NC}"
sudo $PACKAGE_MANAGER update -y
sudo $PACKAGE_MANAGER upgrade -y

# Install dependencies
echo -e "${YELLOW}Installing dependencies...${NC}"
sudo $PACKAGE_MANAGER install -y curl wget git build-essential

# Create swap file for low-RAM instances
echo -e "${YELLOW}Creating 4GB swap file...${NC}"
sudo fallocate -l 4G /swapfile 2>/dev/null || sudo dd if=/dev/zero of=/swapfile bs=1M count=4096
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab

# Install Go
if ! command -v go >/dev/null 2>&1; then
    echo -e "${YELLOW}Installing Go...${NC}"
    wget -q https://go.dev/dl/go1.23.2.linux-amd64.tar.gz
    sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.23.2.linux-amd64.tar.gz
    echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
    export PATH=$PATH:/usr/local/go/bin
    rm go1.23.2.linux-amd64.tar.gz
fi

# Install Docker
if ! command -v docker >/dev/null 2>&1; then
    echo -e "${YELLOW}Installing Docker...${NC}"
    curl -fsSL https://get.docker.com -o get-docker.sh
    sudo sh get-docker.sh
    sudo usermod -aG docker $USER
    rm get-docker.sh
fi

# Clone or update Vantablack repo
if [[ ! -d "Cripto" ]]; then
    echo -e "${YELLOW}Cloning Vantablack repository...${NC}"
    git clone https://github.com/alexlopez00guino/Cripto.git
fi
cd Cripto

# Install Go dependencies
echo -e "${YELLOW}Installing Go dependencies...${NC}"
go mod download

# Create directory structure
echo -e "${YELLOW}Creating directory structure...${NC}"
mkdir -p ~/.vantablack/data
mkdir -p ~/.vantablack/logs

# Auto-DB-Init: Initialize BadgerDB with genesis block
echo -e "${YELLOW}Initializing database with genesis block...${NC}"
go run ./cmd/vantad --init-db

# Build binaries
echo -e "${YELLOW}Building Vantablack binaries...${NC}"
go build -ldflags="-s -w" -o bin/vantad ./cmd/vantad
go build -ldflags="-s -w" -o bin/vanta-wallet ./cmd/vanta-wallet
go build -ldflags="-s -w" -o bin/vanta-miner ./cmd/vanta-miner
go build -ldflags="-s -w" -o bin/vanta-test-stress ./cmd/vanta-test-stress

# Move to /usr/local/bin
echo -e "${YELLOW}Installing binaries to /usr/local/bin...${NC}"
sudo cp bin/* /usr/local/bin/

# Setup systemd service
echo -e "${YELLOW}Setting up systemd service...${NC}"
sudo tee /etc/systemd/system/vantad.service > /dev/null <<EOF
[Unit]
Description=Vantablack Daemon
After=network.target

[Service]
Type=simple
User=vanta
ExecStart=/usr/local/bin/vantad
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable vantad
sudo systemctl start vantad

# SSH Hardening
echo -e "${YELLOW}Hardening SSH configuration...${NC}"
SSH_PORT=$((RANDOM % 64512 + 1024))  # Random port between 1024-65535
sudo sed -i "s/#Port 22/Port $SSH_PORT/" /etc/ssh/sshd_config
sudo sed -i 's/#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config
sudo sed -i 's/PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config
sudo systemctl restart sshd
echo -e "${GREEN}SSH hardened. New port: $SSH_PORT${NC}"
echo -e "${YELLOW}Make sure to add your .pem key to ~/.ssh/authorized_keys${NC}"

# Check ports
echo -e "${YELLOW}Checking ports...${NC}"
if sudo netstat -tlnp | grep :8333 >/dev/null 2>&1; then
    echo -e "${GREEN}✓ P2P port 8333 open${NC}"
else
    echo -e "${RED}✗ P2P port 8333 not open${NC}"
fi

if sudo netstat -tlnp | grep :8080 >/dev/null 2>&1; then
    echo -e "${GREEN}✓ HTTP port 8080 open${NC}"
else
    echo -e "${RED}✗ HTTP port 8080 not open${NC}"
fi

echo -e "${GREEN}🎉 Vantablack setup complete!${NC}"
echo ""
echo "Next steps:"
echo "1. Create a wallet: vanta-wallet create"
echo "2. Start mining: vanta-miner http://localhost:8080"
echo "3. Check status: vanta-wallet balance <address>"
echo ""
echo "For Oracle Cloud deployment, run: ./oci-firewall.sh"