package core

import (
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"

	"github.com/alexlopez00guino/Cripto/internal/types"
	"github.com/btcsuite/btcd/btcec/v2"
	ecdsa "github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcutil/base58"
	"github.com/btcsuite/btcutil/bech32"
	"golang.org/x/crypto/ripemd160"
)

type MempoolItem struct {
	tx       *types.Transaction
	priority float64
	size     int
	index    int
}

type txHeap []*MempoolItem

type Mempool struct {
	items      map[string]*MempoolItem
	heap       txHeap
	currentSize int
	sizeLimit   int
	mu          sync.Mutex
}

func (h txHeap) Len() int { return len(h) }
func (h txHeap) Less(i, j int) bool { return h[i].priority > h[j].priority }
func (h txHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}
func (h *txHeap) Push(x any) {
	item := x.(*MempoolItem)
	item.index = len(*h)
	*h = append(*h, item)
}
func (h *txHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	item.index = -1
	*h = old[:n-1]
	return item
}

func NewMempool(limit int) *Mempool {
	if limit <= 0 {
		limit = 20 << 20
	}
	return &Mempool{
		items:     make(map[string]*MempoolItem),
		heap:      make(txHeap, 0, 128),
		sizeLimit: limit,
	}
}

func TxID(tx *types.Transaction) string {
	hash := HashTransaction(tx)
	return fmt.Sprintf("%x", hash[:])
}

func TransactionSize(tx *types.Transaction) int {
	return len(serializeTransaction(tx))
}

func TransactionFee(tx *types.Transaction, prevUTXOs []*types.UTXO) (uint64, error) {
	if len(prevUTXOs) != len(tx.Inputs) {
		return 0, errors.New("prev utxos count does not match inputs")
	}
	var inputSum uint64
	for _, utxo := range prevUTXOs {
		inputSum += utxo.Output.Value
	}
	var outputSum uint64
	for _, output := range tx.Outputs {
		outputSum += output.Value
	}
	if outputSum > inputSum {
		return 0, errors.New("negative fee: outputs exceed inputs")
	}
	return inputSum - outputSum, nil
}

func HashTransaction(tx *types.Transaction) [32]byte {
	return DoubleSHA256(serializeTransaction(tx))
}

func SerializeForSignature(tx *types.Transaction, inputIndex int) []byte {
	buf := bytes.NewBuffer(nil)
	binary.Write(buf, binary.BigEndian, tx.Version)
	binary.Write(buf, binary.BigEndian, uint32(len(tx.Inputs)))
	for i, input := range tx.Inputs {
		buf.Write(input.PrevTxID[:])
		binary.Write(buf, binary.BigEndian, input.PrevIndex)
		if i == inputIndex {
			binary.Write(buf, binary.BigEndian, uint32(len(input.PubKey)))
			buf.Write(input.PubKey)
		} else {
			binary.Write(buf, binary.BigEndian, uint32(0))
		}
		binary.Write(buf, binary.BigEndian, input.Sequence)
	}
	binary.Write(buf, binary.BigEndian, uint32(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		binary.Write(buf, binary.BigEndian, output.Value)
		binary.Write(buf, binary.BigEndian, uint32(len(output.ScriptPubKey)))
		buf.Write(output.ScriptPubKey)
	}
	binary.Write(buf, binary.BigEndian, tx.LockTime)
	return buf.Bytes()
}

func SignTransactionInput(tx *types.Transaction, inputIndex int, priv *btcec.PrivateKey) error {
	if inputIndex < 0 || inputIndex >= len(tx.Inputs) {
		return errors.New("input index out of range")
	}
	hash := DoubleSHA256(SerializeForSignature(tx, inputIndex))
	sig := ecdsa.Sign(priv, hash[:])
	if sig == nil {
		return errors.New("failed to sign transaction input")
	}
	tx.Inputs[inputIndex].Signature = sig.Serialize()
	tx.Inputs[inputIndex].PubKey = priv.PubKey().SerializeCompressed()
	return nil
}

func VerifyTransactionInput(tx *types.Transaction, inputIndex int) error {
	if inputIndex < 0 || inputIndex >= len(tx.Inputs) {
		return errors.New("input index out of range")
	}
	input := tx.Inputs[inputIndex]
	if len(input.Signature) == 0 || len(input.PubKey) == 0 {
		return errors.New("missing signature or public key")
	}
	pub, err := btcec.ParsePubKey(input.PubKey)
	if err != nil {
		return err
	}
	hash := DoubleSHA256(SerializeForSignature(tx, inputIndex))
	signature, err := ecdsa.ParseDERSignature(input.Signature)
	if err != nil {
		return err
	}
	if !signature.Verify(hash[:], pub) {
		return errors.New("transaction input signature invalid")
	}
	return nil
}

func VerifyTransaction(tx *types.Transaction) error {
	if len(tx.Inputs) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(tx.Inputs))
	for idx := range tx.Inputs {
		key := fmt.Sprintf("%x:%d", tx.Inputs[idx].PrevTxID, tx.Inputs[idx].PrevIndex)
		if _, ok := seen[key]; ok {
			return errors.New("duplicate input in transaction")
		}
		seen[key] = struct{}{}
		if err := VerifyTransactionInput(tx, idx); err != nil {
			return err
		}
	}
	return nil
}

func serializeTransaction(tx *types.Transaction) []byte {
	buf := bytes.NewBuffer(nil)
	binary.Write(buf, binary.BigEndian, tx.Version)
	binary.Write(buf, binary.BigEndian, uint32(len(tx.Inputs)))
	for _, input := range tx.Inputs {
		buf.Write(input.PrevTxID[:])
		binary.Write(buf, binary.BigEndian, input.PrevIndex)
		binary.Write(buf, binary.BigEndian, uint32(len(input.Signature)))
		buf.Write(input.Signature)
		binary.Write(buf, binary.BigEndian, uint32(len(input.PubKey)))
		buf.Write(input.PubKey)
		binary.Write(buf, binary.BigEndian, input.Sequence)
	}
	binary.Write(buf, binary.BigEndian, uint32(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		binary.Write(buf, binary.BigEndian, output.Value)
		binary.Write(buf, binary.BigEndian, uint32(len(output.ScriptPubKey)))
		buf.Write(output.ScriptPubKey)
	}
	binary.Write(buf, binary.BigEndian, tx.LockTime)
	return buf.Bytes()
}

func Hash160(data []byte) []byte {
	hash := sha256.Sum256(data)
	rip := ripemd160.New()
	rip.Write(hash[:])
	return rip.Sum(nil)
}

func BuildP2WPKHScript(pubKey []byte) []byte {
	return append([]byte{0x00, 0x14}, Hash160(pubKey)...)
}

func EncodeBech32(hrp string, data []byte) (string, error) {
	converted, err := bech32.ConvertBits(data, 8, 5, true)
	if err != nil {
		return "", err
	}
	return bech32.Encode(hrp, converted)
}

func EncodeBase58Check(prefix, payload []byte) string {
	full := append(prefix, payload...)
	hash := sha256.Sum256(full)
	hash = sha256.Sum256(hash[:])
	checksummed := append(full, hash[0], hash[1], hash[2], hash[3])
	return base58.Encode(checksummed)
}

func (mp *Mempool) Add(tx *types.Transaction, fee uint64) error {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	txID := TxID(tx)
	if _, exists := mp.items[txID]; exists {
		return errors.New("transaction already in mempool")
	}

	size := TransactionSize(tx)
	if size == 0 {
		return errors.New("invalid transaction size")
	}
	priority := float64(fee) / float64(size)
	if size > mp.sizeLimit {
		return errors.New("transaction exceeds mempool limit")
	}

	item := &MempoolItem{tx: tx, priority: priority, size: size}
	heap.Push(&mp.heap, item)
	mp.items[txID] = item
	mp.currentSize += size

	for mp.currentSize > mp.sizeLimit {
		if len(mp.heap) == 0 {
			break
		}
		old := heap.Pop(&mp.heap).(*MempoolItem)
		delete(mp.items, TxID(old.tx))
		mp.currentSize -= old.size
	}
	return nil
}

func (mp *Mempool) Remove(txID string) {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	item, ok := mp.items[txID]
	if !ok {
		return
	}
	heap.Remove(&mp.heap, item.index)
	delete(mp.items, txID)
	mp.currentSize -= item.size
}

func (mp *Mempool) Top(n int) []*types.Transaction {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	if n <= 0 {
		return nil
	}
	count := n
	if count > len(mp.heap) {
		count = len(mp.heap)
	}
	result := make([]*types.Transaction, 0, count)
	for i := 0; i < count; i++ {
		result = append(result, mp.heap[i].tx)
	}
	return result
}
