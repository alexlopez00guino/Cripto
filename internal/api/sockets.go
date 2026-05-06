package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type WebSocketServer struct {
	clients   map[*websocket.Conn]bool
	broadcast chan []byte
	upgrader  websocket.Upgrader
	logger    *zap.Logger
	mu        sync.RWMutex
}

type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func NewWebSocketServer(logger *zap.Logger) *WebSocketServer {
	return &WebSocketServer{
		clients:   make(map[*websocket.Conn]bool),
		broadcast: make(chan []byte),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for demo
			},
		},
		logger: logger,
	}
}

func (ws *WebSocketServer) Start(port string) {
	http.HandleFunc("/ws", ws.handleConnections)
	go ws.handleMessages()

	ws.logger.Info("WebSocket server starting", zap.String("port", port))
	if err := http.ListenAndServe(port, nil); err != nil {
		ws.logger.Fatal("WebSocket server failed", zap.Error(err))
	}
}

func (ws *WebSocketServer) handleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		ws.logger.Error("WebSocket upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	ws.mu.Lock()
	ws.clients[conn] = true
	ws.mu.Unlock()

	ws.logger.Info("New WebSocket client connected")

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			ws.mu.Lock()
			delete(ws.clients, conn)
			ws.mu.Unlock()
			break
		}
	}
}

func (ws *WebSocketServer) handleMessages() {
	for {
		msg := <-ws.broadcast
		ws.mu.RLock()
		for client := range ws.clients {
			err := client.WriteMessage(websocket.TextMessage, msg)
			if err != nil {
				client.Close()
				delete(ws.clients, client)
			}
		}
		ws.mu.RUnlock()
	}
}

func (ws *WebSocketServer) BroadcastBalance(address string, balance float64) {
	msg := Message{
		Type: "balance",
		Data: map[string]interface{}{
			"address": address,
			"balance": balance,
		},
	}
	ws.sendMessage(msg)
}

func (ws *WebSocketServer) BroadcastTransaction(txID string, status string) {
	msg := Message{
		Type: "transaction",
		Data: map[string]interface{}{
			"txID":   txID,
			"status": status,
		},
	}
	ws.sendMessage(msg)
}

func (ws *WebSocketServer) BroadcastHashrate(hashrate float64) {
	msg := Message{
		Type: "hashrate",
		Data: hashrate,
	}
	ws.sendMessage(msg)
}

func (ws *WebSocketServer) BroadcastBlock(height uint32, hash string) {
	msg := Message{
		Type: "block",
		Data: map[string]interface{}{
			"height": height,
			"hash":   hash,
		},
	}
	ws.sendMessage(msg)
}

func (ws *WebSocketServer) sendMessage(msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		ws.logger.Error("Failed to marshal message", zap.Error(err))
		return
	}
	select {
	case ws.broadcast <- data:
	default:
		ws.logger.Warn("Broadcast channel full, dropping message")
	}
}

// Simulate real-time updates (for demo)
func (ws *WebSocketServer) StartDemoUpdates() {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			ws.BroadcastBalance("demo_address", 100.0)
			ws.BroadcastHashrate(1000.0)
			ws.BroadcastBlock(12345, "abcd...")
		}
	}()
}