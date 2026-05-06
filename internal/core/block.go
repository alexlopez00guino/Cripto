package core

import (
	"container/list"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"

	"github.com/alexlopez00guino/Cripto/internal/types"
	"github.com/alexlopez00guino/Cripto/pkg/db"
	"go.uber.org/zap"
)

type cacheEntry struct {
	key     []byte
	utxo    types.UTXO
	dirty   bool
	deleted bool
}

type LRUCache struct {
	capacity int
	ll       *list.List
	items    map[string]*list.Element
}

type ChainState struct {
	db     *db.DB
	cache  *LRUCache
	mu     sync.RWMutex
	logger *zap.Logger
}

func newLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		ll:       list.New(),
		items:    make(map[string]*list.Element, capacity),
	}
}

func (c *LRUCache) keyString(key []byte) string {
	return string(key)
}

func (c *LRUCache) Get(key []byte) (*types.UTXO, bool) {
	index := c.keyString(key)
	element, ok := c.items[index]
	if !ok {
		return nil, false
	}
	c.ll.MoveToFront(element)
	entry := element.Value.(*cacheEntry)
	if entry.deleted {
		return nil, false
	}
	return &entry.utxo, true
}

func (c *LRUCache) Put(key []byte, utxo types.UTXO, dirty bool, deleted bool) *cacheEntry {
	index := c.keyString(key)
	if element, ok := c.items[index]; ok {
		entry := element.Value.(*cacheEntry)
		entry.utxo = utxo
		entry.dirty = dirty
		entry.deleted = deleted
		c.ll.MoveToFront(element)
		return nil
	}

	entry := &cacheEntry{key: append([]byte(nil), key...), utxo: utxo, dirty: dirty, deleted: deleted}
	element := c.ll.PushFront(entry)
	c.items[index] = element
	if c.ll.Len() > c.capacity {
		return c.evict()
	}
	return nil
}

func (c *LRUCache) evict() *cacheEntry {
	back := c.ll.Back()
	if back == nil {
		return nil
	}
	entry := back.Value.(*cacheEntry)
	c.ll.Remove(back)
	delete(c.items, c.keyString(entry.key))
	return entry
}

func (c *LRUCache) Delete(key []byte) {
	index := c.keyString(key)
	if element, ok := c.items[index]; ok {
		c.ll.MoveToFront(element)
		entry := element.Value.(*cacheEntry)
		entry.deleted = true
		entry.dirty = true
	}
}

func NewChainState(store *db.DB, capacity int, logger *zap.Logger) *ChainState {
	if capacity <= 0 {
		capacity = 4096
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ChainState{
		db:     store,
		cache:  newLRUCache(capacity),
		logger: logger,
	}
}

func (cs *ChainState) persistEntry(entry *cacheEntry) error {
	if entry == nil {
		return nil
	}
	if entry.deleted {
		return cs.db.Delete(entry.key)
	}
	if entry.dirty {
		payload, err := serializeUTXO(entry.utxo)
		if err != nil {
			return err
		}
		return cs.db.Set(entry.key, payload)
	}
	return nil
}

func (cs *ChainState) GetUTXO(txid [32]byte, index uint32) (*types.UTXO, error) {
	key := db.UTXOKey(txid, index)
	cs.mu.RLock()
	if utxo, ok := cs.cache.Get(key); ok {
		cs.mu.RUnlock()
		return utxo, nil
	}
	cs.mu.RUnlock()

	payload, err := cs.db.Get(key)
	if err != nil {
		return nil, err
	}

	utxo, err := deserializeUTXO(payload)
	if err != nil {
		return nil, err
	}

	cs.mu.Lock()
	cs.cache.Put(key, *utxo, false, false)
	cs.mu.Unlock()
	return utxo, nil
}

func (cs *ChainState) AddUTXO(utxo types.UTXO) error {
	key := db.UTXOKey(utxo.TxID, utxo.Index)
	cs.mu.Lock()
	evicted := cs.cache.Put(key, utxo, true, false)
	cs.mu.Unlock()
	if evicted != nil {
		return cs.persistEntry(evicted)
	}
	return nil
}

func (cs *ChainState) SpendUTXO(txid [32]byte, index uint32) error {
	key := db.UTXOKey(txid, index)
	cs.mu.Lock()
	cs.cache.Delete(key)
	cs.mu.Unlock()
	return nil
}

func (cs *ChainState) Flush() error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	for e := cs.cache.ll.Front(); e != nil; e = e.Next() {
		entry := e.Value.(*cacheEntry)
		if entry.dirty {
			if err := cs.persistEntry(entry); err != nil {
				return err
			}
			entry.dirty = false
		}
	}
	return nil
}

func (cs *ChainState) Close() error {
	return cs.db.Close()
}

func serializeUTXO(utxo types.UTXO) ([]byte, error) {
	scriptLen := len(utxo.Output.ScriptPubKey)
	buf := make([]byte, 32+4+8+4+scriptLen)
	copy(buf[:32], utxo.TxID[:])
	binary.BigEndian.PutUint32(buf[32:36], utxo.Index)
	binary.BigEndian.PutUint64(buf[36:44], utxo.Output.Value)
	binary.BigEndian.PutUint32(buf[44:48], uint32(scriptLen))
	copy(buf[48:], utxo.Output.ScriptPubKey)
	return buf, nil
}

func deserializeUTXO(data []byte) (*types.UTXO, error) {
	if len(data) < 48 {
		return nil, errors.New("invalid utxo payload")
	}
	var utxo types.UTXO
	copy(utxo.TxID[:], data[:32])
	utxo.Index = binary.BigEndian.Uint32(data[32:36])
	utxo.Output.Value = binary.BigEndian.Uint64(data[36:44])
	scriptLen := binary.BigEndian.Uint32(data[44:48])
	if len(data) != int(48+scriptLen) {
		return nil, errors.New("invalid utxo payload size")
	}
	utxo.Output.ScriptPubKey = append([]byte(nil), data[48:]...)
	return &utxo, nil
}

// func ComputeMerkleRoot(transactions []types.Transaction) ([32]byte, error) {
// 	var empty [32]byte
// 	if len(transactions) == 0 {
// 		return empty, errors.New("empty transaction list")
// 	}
// 	hashes := make([][32]byte, len(transactions))
// 	for i, tx := range transactions {
// 		hashes[i] = HashTransaction(&tx)
// 	}

// 	for len(hashes) > 1 {
// 		if len(hashes)%2 != 0 {
// 			hashes = append(hashes, hashes[len(hashes)-1])
// 		}
// 		next := make([][32]byte, 0, len(hashes)/2)
// 		for i := 0; i < len(hashes); i += 2 {
// 			combined := append(hashes[i][:], hashes[i+1][:]...)
// 			next[i/2] = DoubleSHA256(combined)
// 		}
// 		hashes = next
// 	}

// 	return hashes[0], nil
// }

// func VerifyMerkleProof(root [32]byte, proof types.MerkleProof) bool {
// 	hash := proof.LeafHash[:]
// 	for i, sibling := range proof.Branch {
// 		if ((proof.Index >> i) & 1) == 1 {
// 			h := DoubleSHA256(append(sibling, hash...))
// 			hash = h[:]
// 		} else {
// 			h := DoubleSHA256(append(hash, sibling...))
// 			hash = h[:]
// 		}
// 	}
// 	var computed [32]byte
// 	copy(computed[:], hash)
// 	return computed == root
// }

func ValidateBlock(b *types.Block, cs *ChainState, logger *zap.Logger) error {
	if logger == nil {
		logger = zap.NewNop()
	}
	logger.Info("validating block", zap.Uint32("height", b.Header.Height))

	root, err := ComputeMerkleRoot(b.Transactions)
	if err != nil {
		return err
	}
	if root != b.Header.MerkleRoot {
		return errors.New("merkle root mismatch")
	}

	ok, err := ValidateProofOfWork(&b.Header)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("invalid proof-of-work")
	}

	seen := make(map[string]struct{}, 256)
	for txIndex, tx := range b.Transactions {
		if len(tx.Inputs) == 0 && txIndex != 0 {
			return errors.New("non-coinbase tx without inputs")
		}

		inputSum := uint64(0)
		for idx, input := range tx.Inputs {
			key := fmt.Sprintf("%x:%d", input.PrevTxID, input.PrevIndex)
			if _, ok := seen[key]; ok {
				return fmt.Errorf("double spend detected in block: %s", key)
			}
			seen[key] = struct{}{}

			utxo, err := cs.GetUTXO(input.PrevTxID, input.PrevIndex)
			if err != nil {
				return err
			}
			if err := VerifyTransactionInput(&tx, idx); err != nil {
				return err
			}
			inputSum += utxo.Output.Value
		}

		outputSum := uint64(0)
		for _, output := range tx.Outputs {
			outputSum += output.Value
		}
		if len(tx.Inputs) > 0 && outputSum > inputSum {
			return errors.New("transaction outputs exceed inputs")
		}
	}

	logger.Info("block validated", zap.Uint32("height", b.Header.Height), zap.Int("tx_count", len(b.Transactions)))
	return nil
}
