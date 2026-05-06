package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"math/big"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/alexlopez00guino/Cripto/internal/types"
)

const (
	TargetSpacingSeconds int64 = 150
	RetargetInterval    int64 = 2016
	MaxBits             = 0x1d00ffff
)

var maxTarget = func() *big.Int {
	result := new(big.Int)
	result.SetBytes([]byte{0x00, 0x00, 0xff, 0xff, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
	return result
}()

func DoubleSHA256(data []byte) [32]byte {
	hash := sha256.Sum256(data)
	return sha256.Sum256(hash[:])
}

func SerializeHeader(header *types.BlockHeader) []byte {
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

func CompactToBig(bits uint32) *big.Int {
	exponent := uint(bits >> 24)
	mantissa := bits & 0x007fffff
	target := new(big.Int).SetUint64(uint64(mantissa))
	if exponent <= 3 {
		target.Rsh(target, 8*(3-exponent))
	} else {
		target.Lsh(target, 8*(exponent-3))
	}
	return target
}

func BigToCompact(target *big.Int) uint32 {
	bytes := target.Bytes()
	size := len(bytes)
	if size == 0 {
		return 0
	}
	var compact uint32
	if size <= 3 {
		compact = uint32(bytes[0]) << 16
		if size > 1 {
			compact |= uint32(bytes[1]) << 8
		}
		if size > 2 {
			compact |= uint32(bytes[2])
		}
		compact |= uint32(8*(3-size)) << 24
	} else {
		compact = uint32(bytes[0])<<16 | uint32(bytes[1])<<8 | uint32(bytes[2])
		compact |= uint32(size-3) << 24
	}
	if compact&0x00800000 != 0 {
		compact >>= 8
		compact += 0x01000000
	}
	if compact > 0x7fffffff {
		compact &= 0x7fffffff
	}
	return compact
}

func ValidateProofOfWork(header *types.BlockHeader) (bool, error) {
	target := CompactToBig(header.Bits)
	if target.Cmp(big.NewInt(0)) <= 0 {
		return false, errors.New("invalid target")
	}
	if target.Cmp(maxTarget) > 0 {
		return false, errors.New("target above maximum")
	}
	hash := DoubleSHA256(SerializeHeader(header))
	hashInt := new(big.Int).SetBytes(hash[:])
	return hashInt.Cmp(target) <= 0, nil
}

func MineBlock(header types.BlockHeader, workers int, stopCh <-chan struct{}) (uint64, [32]byte, error) {
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	target := CompactToBig(header.Bits)
	if target.Cmp(big.NewInt(0)) <= 0 {
		return 0, [32]byte{}, errors.New("invalid target")
	}

	var foundNonce uint64
	var foundHash [32]byte
	var found atomic.Bool
	finished := make(chan struct{})
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(offset uint64) {
			defer wg.Done()
			for nonce := offset; nonce != math.MaxUint64; nonce += uint64(workers) {
				if found.Load() {
					return
				}
				select {
				case <-stopCh:
					return
				default:
				}
				local := header
				local.Nonce = nonce
				hash := DoubleSHA256(SerializeHeader(&local))
				hashInt := new(big.Int).SetBytes(hash[:])
				if hashInt.Cmp(target) <= 0 {
					if found.CompareAndSwap(false, true) {
						foundNonce = nonce
						foundHash = hash
						close(finished)
					}
					return
				}
			}
		}(uint64(worker))
	}

	select {
	case <-finished:
		wg.Wait()
		return foundNonce, foundHash, nil
	case <-stopCh:
		wg.Wait()
		if found.Load() {
			return foundNonce, foundHash, nil
		}
		return 0, [32]byte{}, errors.New("mining cancelled")
	}
}

func CalculateNextWorkRequired(blocks []*types.BlockHeader) (uint32, error) {
	if len(blocks) == 0 {
		return 0, errors.New("no blocks available for difficulty calculation")
	}
	last := blocks[len(blocks)-1]
	if len(blocks) == 1 {
		return last.Bits, nil
	}
	first := blocks[0]
	actualTimespan := int64(last.Timestamp) - int64(first.Timestamp)
	minimum := TargetSpacingSeconds / 4
	maximum := TargetSpacingSeconds * 4
	if actualTimespan < minimum {
		actualTimespan = minimum
	}
	if actualTimespan > maximum {
		actualTimespan = maximum
	}
	oldTarget := CompactToBig(last.Bits)
	newTarget := new(big.Int).Mul(oldTarget, big.NewInt(actualTimespan))
	newTarget.Div(newTarget, big.NewInt(TargetSpacingSeconds))
	if newTarget.Cmp(maxTarget) > 0 {
		newTarget = new(big.Int).Set(maxTarget)
	}
	return BigToCompact(newTarget), nil
}
