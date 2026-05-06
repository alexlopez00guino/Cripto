package db

import (
	"encoding/binary"
	"errors"

	"github.com/dgraph-io/badger/v4"
	"go.uber.org/zap"
)

type DB struct {
	inner  *badger.DB
	logger *zap.Logger
}

func Open(path string, logger *zap.Logger) (*DB, error) {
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
	return &DB{inner: inner, logger: logger}, nil
}

func (d *DB) Close() error {
	return d.inner.Close()
}

func (d *DB) Get(key []byte) ([]byte, error) {
	if key == nil {
		return nil, errors.New("key cannot be nil")
	}
	var value []byte
	err := d.inner.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		value, err = item.ValueCopy(nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	return value, nil
}

func (d *DB) Set(key, value []byte) error {
	if key == nil {
		return errors.New("key cannot be nil")
	}
	return d.inner.Update(func(txn *badger.Txn) error {
		return txn.Set(key, value)
	})
}

func (d *DB) Delete(key []byte) error {
	if key == nil {
		return errors.New("key cannot be nil")
	}
	return d.inner.Update(func(txn *badger.Txn) error {
		return txn.Delete(key)
	})
}

func (d *DB) Scan(prefix []byte, visitor func(key, value []byte) error) error {
	if prefix == nil {
		return errors.New("prefix cannot be nil")
	}
	return d.inner.View(func(txn *badger.Txn) error {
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

func UTXOKey(txid [32]byte, index uint32) []byte {
	key := make([]byte, 5+32+4)
	copy(key[:5], []byte("utxo:"))
	copy(key[5:37], txid[:])
	binary.BigEndian.PutUint32(key[37:], index)
	return key
}
