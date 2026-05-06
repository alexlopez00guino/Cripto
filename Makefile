.PHONY: all clean vantad vanta-wallet vanta-miner

all: vantad vanta-wallet vanta-miner

vantad:
	go build -ldflags="-s -w" -o bin/vantad ./cmd/vantad

vanta-wallet:
	go build -ldflags="-s -w" -o bin/vanta-wallet ./cmd/vanta-wallet

vanta-miner:
	go build -ldflags="-s -w" -o bin/vanta-miner ./cmd/vanta-miner

clean:
	rm -rf bin/

bin:
	mkdir -p bin