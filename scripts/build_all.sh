#!/bin/bash

set -e

echo "Building Vantablack binaries for multiple platforms..."

# Create bin directory
mkdir -p bin

# Build for Linux (AMD64)
echo "Building for Linux AMD64..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-node-linux ./cmd/vantad
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-wallet-linux ./cmd/vanta-wallet
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-miner-linux ./cmd/vanta-miner

# Build for Linux (ARM64) - for Oracle Always Free
echo "Building for Linux ARM64..."
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o bin/vanta-node-linux-arm64 ./cmd/vantad
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o bin/vanta-wallet-linux-arm64 ./cmd/vanta-wallet
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o bin/vanta-miner-linux-arm64 ./cmd/vanta-miner

# Build for Windows
echo "Building for Windows AMD64..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-node-win.exe ./cmd/vantad
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-wallet-win.exe ./cmd/vanta-wallet
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-miner-win.exe ./cmd/vanta-miner

# Build for macOS
echo "Building for macOS AMD64..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-node-mac ./cmd/vantad
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-wallet-mac ./cmd/vanta-wallet
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/vanta-miner-mac ./cmd/vanta-miner

# Build for macOS ARM64 (Apple Silicon)
echo "Building for macOS ARM64..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/vanta-node-mac-arm64 ./cmd/vantad
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/vanta-wallet-mac-arm64 ./cmd/vanta-wallet
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/vanta-miner-mac-arm64 ./cmd/vanta-miner

echo "All binaries built successfully!"
echo "Binaries are in the bin/ directory."