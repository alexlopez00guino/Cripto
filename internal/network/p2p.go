package network

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/libp2p/go-libp2p/p2p/discovery/routing"
	"github.com/libp2p/go-libp2p/p2p/protocol/ping"
	"github.com/multiformats/go-multiaddr"
	"go.uber.org/zap"
)

type P2PNetwork struct {
	host   host.Host
	dht    *routing.RoutingDiscovery
	logger *zap.Logger
	peers  map[peer.ID]bool
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
}

func NewP2PNetwork(logger *zap.Logger) (*P2PNetwork, error) {
	ctx, cancel := context.WithCancel(context.Background())

	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
		libp2p.Ping(false),
	)
	if err != nil {
		cancel()
		return nil, err
	}

	dht, err := routing.NewRoutingDiscovery(h)
	if err != nil {
		cancel()
		h.Close()
		return nil, err
	}

	return &P2PNetwork{
		host:   h,
		dht:    dht,
		logger: logger,
		peers:  make(map[peer.ID]bool),
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

func (p *P2PNetwork) Start() error {
	p.logger.Info("Starting P2P network", zap.String("peerID", p.host.ID().String()))

	// Start mDNS discovery
	mdnsService := mdns.NewMdnsService(p.host, "vantablack", p)
	if err := mdnsService.Start(); err != nil {
		return err
	}

	// Advertise ourselves
	routingDiscovery, err := routing.NewRoutingDiscovery(p.host)
	if err != nil {
		return err
	}
	routingDiscovery.Advertise(p.ctx, "vantablack")

	// Find peers
	go p.discoverPeers()

	return nil
}

func (p *P2PNetwork) Stop() {
	p.cancel()
	p.host.Close()
}

func (p *P2PNetwork) discoverPeers() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			peerChan, err := p.dht.FindPeers(p.ctx, "vantablack")
			if err != nil {
				p.logger.Error("Failed to find peers", zap.Error(err))
				continue
			}

			for peer := range peerChan {
				if peer.ID == p.host.ID() {
					continue
				}
				p.addPeer(peer.ID)
				p.logger.Info("Discovered peer", zap.String("peerID", peer.ID.String()))
			}
		}
	}
}

func (p *P2PNetwork) addPeer(peerID peer.ID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.peers[peerID] = true
}

func (p *P2PNetwork) GetPeers() []peer.ID {
	p.mu.RLock()
	defer p.mu.RUnlock()
	peers := make([]peer.ID, 0, len(p.peers))
	for peerID := range p.peers {
		peers = append(peers, peerID)
	}
	return peers
}

func (p *P2PNetwork) GossipBlock(blockHash string) {
	peers := p.GetPeers()
	for _, peerID := range peers {
		// Send block hash to peer (placeholder for actual gossip protocol)
		p.logger.Info("Gossiping block", zap.String("blockHash", blockHash), zap.String("peer", peerID.String()))
	}
}

// HandlePeerFound implements mdns.Notifee
func (p *P2PNetwork) HandlePeerFound(pi peer.AddrInfo) {
	p.logger.Info("mDNS peer found", zap.String("peerID", pi.ID.String()))
	p.addPeer(pi.ID)
	if err := p.host.Connect(p.ctx, pi); err != nil {
		p.logger.Error("Failed to connect to peer", zap.Error(err))
	}
}