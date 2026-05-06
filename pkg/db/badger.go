package db

import (
	"github.com/dgraph-io/badger/v4"
	"go.uber.org/zap"
)

// BadgerDB wraps BadgerDB with atomic batch operations for blockchain state.
type BadgerDB struct {
	db     *badger.DB
	logger *zap.Logger
}

// NewBadgerDB opens a new BadgerDB instance.
func NewBadgerDB(path string, logger *zap.Logger) (*BadgerDB, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	opts := badger.DefaultOptions(path).
		WithLoggingLevel(badger.ERROR).
		WithLogger(nil)
	inner, err := badger.Open(opts)
	if err != nil {
		return nil, err
	}
	return &BadgerDB{db: inner, logger: logger}, nil
}

// Close closes the database.
func (b *BadgerDB) Close() error {
	return b.db.Close()
}

// Get retrieves a value by key.
func (b *BadgerDB) Get(key []byte) ([]byte, error) {
	var value []byte
	err := b.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		value, err = item.ValueCopy(nil)
		return err
	})
	return value, err
}

// Set sets a key-value pair.
func (b *BadgerDB) Set(key, value []byte) error {
	return b.db.Update(func(txn *badger.Txn) error {
		return txn.Set(key, value)
	})
}

// Delete deletes a key.
func (b *BadgerDB) Delete(key []byte) error {
	return b.db.Update(func(txn *badger.Txn) error {
		return txn.Delete(key)
	})
}

// AtomicUpdate performs atomic updates using WriteBatch.
func (b *BadgerDB) AtomicUpdate(updates map[string][]byte, deletes []string) error {
	wb := b.db.NewWriteBatch()
	defer wb.Cancel()

	for key, value := range updates {
		if err := wb.Set([]byte(key), value); err != nil {
			return err
		}
	}
	for _, key := range deletes {
		if err := wb.Delete([]byte(key)); err != nil {
			return err
		}
	}

	return wb.Flush()
}

// Scan iterates over keys with a prefix.
func (b *BadgerDB) Scan(prefix []byte, visitor func(key, value []byte) error) error {
	return b.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = true
		it := txn.NewIterator(opts)
		defer it.Close()
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			val, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}
			if err := visitor(item.KeyCopy(nil), val); err != nil {
				return err
			}
		}
		return nil
	})
}

// UTXOKey generates a key for UTXO storage.
// func UTXOKey(txid [32]byte, index uint32) []byte {
// 	key := make([]byte, 5+32+4)
// 	copy(key[:5], []byte("utxo:"))
// 	copy(key[5:37], txid[:])
// 	binary.BigEndian.PutUint32(key[37:], index)
// 	return key
// }