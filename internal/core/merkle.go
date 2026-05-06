package core

import (
	"errors"
	"sort"

	"github.com/alexlopez00guino/Cripto/internal/types"
	"github.com/vmihailenco/msgpack/v5"
)

const (
	// PrefixBlock is the binary key prefix for block storage.
	PrefixBlock byte = 0x01
	// PrefixTx is the binary key prefix for transaction storage.
	PrefixTx byte = 0x02
	// PrefixUTXO is the binary key prefix for UTXO entries.
	PrefixUTXO byte = 0x03
)

var (
	// Checkpoints defines hardcoded block heights and hashes for early chain anchoring.
	// Replace these placeholder values with the protocol's actual checkpoint hashes.
	Checkpoints = map[uint32][32]byte{
		0:    {0x6b, 0x61, 0x70, 0x69, 0x64, 0x61, 0x74, 0x61, 0x2d, 0x67, 0x65, 0x6e, 0x65, 0x73, 0x69, 0x73, 0x2d, 0x68, 0x61, 0x73, 0x68, 0x2d, 0x76, 0x6e, 0x62, 0x2d, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30},
		1000: {0x1c, 0x46, 0x98, 0x11, 0x5a, 0xa3, 0x8b, 0x72, 0xf0, 0x2c, 0xb3, 0x55, 0x84, 0x4e, 0x11, 0xea, 0x7c, 0x77, 0x01, 0x15, 0x9d, 0xc4, 0x9f, 0x0c, 0xf9, 0x08, 0x0a, 0x6a, 0x19, 0x47, 0xca, 0x8b},
		2000: {0x2d, 0x76, 0x85, 0x33, 0x44, 0x86, 0x0f, 0x91, 0xad, 0x6a, 0x23, 0x12, 0x17, 0x25, 0xfb, 0x6a, 0xe8, 0x77, 0x4f, 0xcd, 0x30, 0x6f, 0x5a, 0xc7, 0x41, 0x19, 0xf0, 0x13, 0xb4, 0x95, 0xd8, 0x92},
	}
)

// SerializeBlock returns a msgpack binary representation of a block.
func SerializeBlock(block *types.Block) ([]byte, error) {
	if block == nil {
		return nil, errors.New("block is nil")
	}
	return msgpack.Marshal(block)
}

// DeserializeBlock restores a block from msgpack binary data.
func DeserializeBlock(data []byte) (*types.Block, error) {
	var block types.Block
	if err := msgpack.Unmarshal(data, &block); err != nil {
		return nil, err
	}
	return &block, nil
}

// ComputeMerkleRoot computes the root of a full Merkle tree for the provided transactions.
func ComputeMerkleRoot(transactions []types.Transaction) ([32]byte, error) {
	var empty [32]byte
	if len(transactions) == 0 {
		return empty, errors.New("empty transaction list")
	}
	hashes := make([][32]byte, len(transactions))
	for i, tx := range transactions {
		hashes[i] = HashTransaction(&tx)
	}

	for len(hashes) > 1 {
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}
		next := make([][32]byte, 0, len(hashes)/2)
		for i := 0; i < len(hashes); i += 2 {
			combined := append(hashes[i][:], hashes[i+1][:]...)
			next = append(next, DoubleSHA256(combined))
		}
		hashes = next
	}

	return hashes[0], nil
}

// GenerateMerkleProof builds a Merkle proof for a transaction at a given index.
func GenerateMerkleProof(transactions []types.Transaction, index int) (types.MerkleProof, error) {
	var proof types.MerkleProof
	if index < 0 || index >= len(transactions) {
		return proof, errors.New("transaction index out of range")
	}

	leaves := make([][32]byte, len(transactions))
	for i, tx := range transactions {
		leaves[i] = HashTransaction(&tx)
	}

	proof.LeafHash = leaves[index]
	proof.Index = uint32(index)

	level := leaves
	for len(level) > 1 {
		if len(level)%2 != 0 {
			level = append(level, level[len(level)-1])
		}
		next := make([][32]byte, 0, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			hashLeft := level[i]
			hashRight := level[i+1]
			next = append(next, DoubleSHA256(append(hashLeft[:], hashRight[:]...)))
			if i == index^1 || i+1 == index {
				if index%2 == 0 {
					proof.Branch = append(proof.Branch, hashRight[:])
				} else {
				proof.Branch = append(proof.Branch, hashLeft[:])
			}
			}
		}
		index /= 2
		level = next
	}

	return proof, nil
}

// VerifyMerkleProof validates a proof for a given root and transaction hash.
func VerifyMerkleProof(root [32]byte, proof types.MerkleProof) bool {
	hash := proof.LeafHash[:]
	for i, sibling := range proof.Branch {
		if ((proof.Index >> i) & 1) == 1 {
			h := DoubleSHA256(append(sibling, hash...))
			hash = h[:]
		} else {
			h := DoubleSHA256(append(hash, sibling...))
			hash = h[:]
		}
	}
	var computed [32]byte
	copy(computed[:], hash)
	return computed == root
}

// MedianTimePast returns the median timestamp of the last 11 block headers.
func MedianTimePast(headers []*types.BlockHeader) uint64 {
	if len(headers) == 0 {
		return 0
	}
	count := len(headers)
	if count > 11 {
		headers = headers[count-11:]
	}
	timestamps := make([]uint64, len(headers))
	for i, header := range headers {
		timestamps[i] = header.Timestamp
	}
	sort.Slice(timestamps, func(i, j int) bool { return timestamps[i] < timestamps[j] })
	return timestamps[len(timestamps)/2]
}

// ValidateBlockTimestamp ensures a block's timestamp is greater than the median past time.
func ValidateBlockTimestamp(header *types.BlockHeader, pastHeaders []*types.BlockHeader) error {
	if header == nil {
		return errors.New("header is nil")
	}
	median := MedianTimePast(pastHeaders)
	if median == 0 {
		return nil
	}
	if header.Timestamp <= median {
		return errors.New("block timestamp is not greater than median time past")
	}
	return nil
}

// ValidateCheckpoint ensures the block hash matches the hardcoded checkpoint for a height.
func ValidateCheckpoint(height uint32, hash [32]byte) error {
	checkpoint, ok := Checkpoints[height]
	if !ok {
		return nil
	}
	if checkpoint != hash {
		return errors.New("block hash does not match checkpoint")
	}
	return nil
}
