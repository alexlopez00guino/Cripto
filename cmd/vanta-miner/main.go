package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/alexlopez00guino/Cripto/internal/types"
)

type BlockTemplate struct {
	Version       uint32 `json:"version"`
	PrevBlockHash string `json:"prev_block_hash"`
	MerkleRoot    string `json:"merkle_root"`
	Timestamp     uint64 `json:"timestamp"`
	Bits          uint32 `json:"bits"`
	Height        uint32 `json:"height"`
}

type Miner struct {
	rpcURL      string
	numWorkers  int
	hashrate    int64
	noncesTried int64
	stop        chan struct{}
}

func NewMiner(rpcURL string) *Miner {
	return &Miner{
		rpcURL:     rpcURL,
		numWorkers: runtime.NumCPU(),
		stop:       make(chan struct{}),
	}
}

func (m *Miner) Start(ui *MinerUI) {
	ui.Start()
	for i := 0; i < m.numWorkers; i++ {
		go m.worker(i, ui)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	ui.Stop()
	close(m.stop)
}

func (m *Miner) worker(id int, ui *MinerUI) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Worker %d panicked: %v, restarting...\n", id, r)
			go m.worker(id, ui) // Restart worker
		}
	}()
	for {
		select {
		case <-m.stop:
			return
		default:
			template, err := m.getBlockTemplate()
			if err != nil {
				time.Sleep(1 * time.Second)
				continue
			}

			m.mineBlock(template, id, ui)
		}
	}
}

func (m *Miner) getBlockTemplate() (*BlockTemplate, error) {
	resp, err := http.Get(m.rpcURL + "/getblocktemplate")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var template BlockTemplate
	if err := json.NewDecoder(resp.Body).Decode(&template); err != nil {
		return nil, err
	}
	return &template, nil
}

func (m *Miner) mineBlock(template *BlockTemplate, workerID int, ui *MinerUI) {
	prevHash, _ := hex.DecodeString(template.PrevBlockHash)
	merkleRoot, _ := hex.DecodeString(template.MerkleRoot)

	header := types.BlockHeader{
		Version:       template.Version,
		PrevBlockHash: [32]byte{},
		MerkleRoot:    [32]byte{},
		Timestamp:     template.Timestamp,
		Bits:          template.Bits,
		Nonce:         0,
		Height:        template.Height,
	}
	copy(header.PrevBlockHash[:], prevHash)
	copy(header.MerkleRoot[:], merkleRoot)

	target := compactToBig(template.Bits)

	startNonce := uint64(workerID) * math.MaxUint64 / uint64(m.numWorkers)
	endNonce := (uint64(workerID) + 1) * math.MaxUint64 / uint64(m.numWorkers)

	for nonce := startNonce; nonce < endNonce; nonce++ {
		select {
		case <-m.stop:
			return
		default:
			header.Nonce = nonce
			hash := doubleSHA256(serializeHeader(&header))
			if new(big.Int).SetBytes(hash[:]).Cmp(target) <= 0 {
				// Found block
				hashStr := hex.EncodeToString(hash[:])
				ui.addBlock(&types.Block{Header: header}, hashStr)
				m.submitBlock(&header)
				return
			}
			atomic.AddInt64(&m.noncesTried, 1)
		}
	}
}

func (m *Miner) submitBlock(header *types.BlockHeader) {
	// Submit to RPC
	fmt.Println("Block found!")
}

func (m *Miner) displayStats() {
	// Removed, now using UI
}

func doubleSHA256(data []byte) [32]byte {
	hash := sha256.Sum256(data)
	return sha256.Sum256(hash[:])
}

func serializeHeader(header *types.BlockHeader) []byte {
	buf := bytes.NewBuffer(nil)
	binary.Write(buf, binary.BigEndian, header.Version)
	buf.Write(header.PrevBlockHash[:])
	buf.Write(header.MerkleRoot[:])
	binary.Write(buf, binary.BigEndian, header.Timestamp)
	binary.Write(buf, binary.BigEndian, header.Bits)
	binary.Write(buf, binary.BigEndian, header.Nonce)
	binary.Write(buf, binary.BigEndian, header.Height)
	return buf.Bytes()
}

func compactToBig(bits uint32) *big.Int {
	exponent := uint(bits >> 24)
	mantissa := bits & 0x007fffff
	target := new(big.Int).SetUint64(uint64(mantissa))
	if exponent <= 3 {
		target.Lsh(target, uint(8*(exponent-3)))
	} else {
		target.Lsh(target, uint(8*(exponent-3)))
	}
	return target
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: vanta-miner <rpc-url>")
		os.Exit(1)
	}
	rpcURL := os.Args[1]
	miner := NewMiner(rpcURL)
	ui := NewMinerUI(miner)
	miner.Start(ui)
}