package wallet

import (
	"bytes"
	"crypto/sha256"
	"errors"

	"github.com/btcsuite/btcutil/base58"
	"github.com/btcsuite/btcutil/bech32"
	"golang.org/x/crypto/ripemd160"
)

const (
	// VNBAddressVersion is the version byte for VNB addresses
	VNBAddressVersion = 0x00
)

func Hash160(data []byte) []byte {
	hash := sha256.Sum256(data)
	rip := ripemd160.New()
	rip.Write(hash[:])
	return rip.Sum(nil)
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

// ValidateAddress checks if the given address is valid with checksum
func ValidateAddress(address string) error {
	decoded := base58.Decode(address)
	if len(decoded) < 5 {
		return errors.New("address too short")
	}

	version := decoded[0]
	if version != VNBAddressVersion {
		return errors.New("invalid address version")
	}

	payload := decoded[:len(decoded)-4]
	checksum := decoded[len(decoded)-4:]

	expectedChecksum := doubleSHA256(payload)[:4]
	if !bytes.Equal(checksum, expectedChecksum) {
		return errors.New("invalid checksum")
	}

	return nil
}

// GenerateAddress creates a VNB address from pubKeyHash with checksum
func GenerateAddress(pubKeyHash []byte) string {
	return EncodeBase58Check([]byte{VNBAddressVersion}, pubKeyHash)
}

func doubleSHA256(data []byte) []byte {
	hash := sha256.Sum256(data)
	hash = sha256.Sum256(hash[:])
	return hash[:]
}
