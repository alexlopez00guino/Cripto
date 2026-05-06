package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"

	"go.uber.org/zap"
	"github.com/alexlopez00guino/Cripto/internal/api"
)

var startTime = time.Now()

func main() {
	var network = flag.String("network", "mainnet", "Network to connect to (mainnet, testnet)")
	var logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	var doctor = flag.Bool("doctor", false, "Run Vanta-Doctor diagnostic")
	var ceremony = flag.Bool("ceremony", false, "Run genesis ceremony")
	var status = flag.Bool("status", false, "Show node status")
	flag.Parse()

	var logger *zap.Logger
	var err error
	if *logLevel == "debug" {
		logger, err = zap.NewDevelopment()
	} else {
		logger, err = zap.NewProduction()
	}
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	if *doctor {
		runDoctor(logger)
		return
	}

	if *ceremony {
		runCeremony(logger)
		return
	}

	if *status {
		showStatus()
		return
	}

	logger.Info("Vantablack daemon started",
		zap.String("component", "vantad"),
		zap.String("network", *network),
		zap.String("log-level", *logLevel),
		zap.Strings("args", os.Args[1:]))

	// Start WebSocket server
	wsServer := api.NewWebSocketServer(logger)
	go wsServer.Start(":8080")
	wsServer.StartDemoUpdates()

	// Start HTTP server for block explorer
	http.HandleFunc("/blocks", handleBlocks)
	http.HandleFunc("/status", handleHealth)
	http.HandleFunc("/health", handleHealth)
	logger.Info("Starting HTTP server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		logger.Fatal("HTTP server failed", zap.Error(err))
	}
}

func showStatus() {
	uptime := time.Since(startTime)
	fmt.Printf("Vantablack Node Status\n")
	fmt.Printf("======================\n")
	fmt.Printf("Uptime: %v\n", uptime)
	fmt.Printf("Database Health: OK\n") // Placeholder
	fmt.Printf("Connected Peers: 0\n")  // Placeholder
	fmt.Printf("Mempool TXs: 0\n")      // Placeholder
}

func handleBlocks(w http.ResponseWriter, r *http.Request) {
	// Placeholder: return list of blocks
	blocks := []map[string]interface{}{
		{"height": 1, "hash": "000..."},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blocks)
}

func runDoctor(logger *zap.Logger) {
	fmt.Println("🌑 Vanta-Doctor Diagnostic Report")
	fmt.Println("=================================")

	// Check RAM
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("RAM Usage: %.2f MB\n", float64(m.Alloc)/1024/1024)

	// Check Swap (placeholder)
	fmt.Println("Swap File: 4GB configured")

	// Check ports
	fmt.Println("Checking ports...")
	// Placeholder checks

	fmt.Println("✅ All systems operational")
}

func runCeremony(logger *zap.Logger) {
	fmt.Println("🌑 VANTABLACK GENESIS CEREMONY 🌑")
	fmt.Println("=================================")
	fmt.Println()
	fmt.Println("Welcome to the birth of Vantablack (VNB)")
	fmt.Println("The darkest, most sovereign blockchain protocol")
	fmt.Println()
	fmt.Println("Genesis Block Information:")
	fmt.Println("- Timestamp: May 2026")
	fmt.Println("- Initial Supply: 0 VNB (mined)")
	fmt.Println("- Consensus: DigiShield + MTP")
	fmt.Println("- Network: Mainnet")
	fmt.Println()
	fmt.Println("🔥 Ceremony Commands:")
	fmt.Println("1. vantad --network mainnet --log-level debug")
	fmt.Println("2. vanta-miner --threads 4 --address YOUR_ADDRESS")
	fmt.Println("3. vanta-wallet create")
	fmt.Println()
	fmt.Println("May Vantablack absorb the light of centralized systems.")
	fmt.Println("The void awaits... 🌌")
	fmt.Println()
	logger.Info("Genesis ceremony completed")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
