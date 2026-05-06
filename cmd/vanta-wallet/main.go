package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"syscall"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcutil"
	"github.com/spf13/cobra"
	"github.com/tyler-smith/go-bip39"
	"golang.org/x/crypto/scrypt"
	"golang.org/x/term"
	"github.com/alexlopez00guino/Cripto/internal/wallet"
)

type Keystore struct {
	EncryptedSeed string `json:"encrypted_seed"`
	Salt          string `json:"salt"`
}

var rootCmd = &cobra.Command{
	Use:   "vanta-wallet",
	Short: "Vanta-Wallet CLI for Vantablack blockchain",
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new wallet",
	Run: func(cmd *cobra.Command, args []string) {
		createWallet()
	},
}

var balanceCmd = &cobra.Command{
	Use:   "balance [address]",
	Short: "Check balance of an address",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		checkBalance(args[0])
	},
}

var sendCmd = &cobra.Command{
	Use:   "send [from] [to] [amount]",
	Short: "Send coins from one address to another",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		sendCoins(args[0], args[1], args[2])
	},
}

var historyCmd = &cobra.Command{
	Use:   "history [address]",
	Short: "Get transaction history for an address",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		getHistory(args[0])
	},
}

var initDBCmd = &cobra.Command{
	Use:   "init-db",
	Short: "Initialize a clean and optimized database",
	Run: func(cmd *cobra.Command, args []string) {
		initDatabase()
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(balanceCmd)
	rootCmd.AddCommand(sendCmd)
	rootCmd.AddCommand(historyCmd)
	rootCmd.AddCommand(initDBCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func createWallet() {
	fmt.Print("Enter passphrase: ")
	passphrase, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		fmt.Println("Error reading passphrase:", err)
		return
	}
	fmt.Println()

	entropy, err := bip39.NewEntropy(128) // 12 words
	if err != nil {
		fmt.Println("Error generating entropy:", err)
		return
	}
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		fmt.Println("Error generating mnemonic:", err)
		return
	}

	seed := bip39.NewSeed(mnemonic, "")
	_, pubKey := btcec.PrivKeyFromBytes(seed[:32])

	// Encrypt seed
	salt := make([]byte, 32)
	rand.Read(salt)
	key, err := scrypt.Key(passphrase, salt, 32768, 8, 1, 32)
	if err != nil {
		fmt.Println("Error deriving key:", err)
		return
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println("Error creating cipher:", err)
		return
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		fmt.Println("Error creating GCM:", err)
		return
	}
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)
	ciphertext := gcm.Seal(nonce, nonce, seed, nil)

	keystore := Keystore{
		EncryptedSeed: hex.EncodeToString(ciphertext),
		Salt:          hex.EncodeToString(salt),
	}

	data, err := json.Marshal(keystore)
	if err != nil {
		fmt.Println("Error marshaling keystore:", err)
		return
	}

	err = os.WriteFile("wallet.dat", data, 0600)
	if err != nil {
		fmt.Println("Error writing keystore:", err)
		return
	}

	fmt.Println("Mnemonic:", mnemonic)
	fmt.Println("Address:", wallet.GenerateAddress(btcutil.Hash160(pubKey.SerializeCompressed())))
}

func checkBalance(address string) {
	if err := wallet.ValidateAddress(address); err != nil {
		fmt.Println("Invalid address:", err)
		return
	}
	// Placeholder: connect to RPC
	fmt.Println("Balance for", address, ": 0 VNB")
}

func sendCoins(from, to, amount string) {
	if err := wallet.ValidateAddress(from); err != nil {
		fmt.Println("Invalid from address:", err)
		return
	}
	if err := wallet.ValidateAddress(to); err != nil {
		fmt.Println("Invalid to address:", err)
		return
	}
	// Placeholder: build tx, sign, send
	fmt.Println("Sending", amount, "from", from, "to", to)
}

func getHistory(address string) {
	if err := wallet.ValidateAddress(address); err != nil {
		fmt.Println("Invalid address:", err)
		return
	}
	// Placeholder
	fmt.Println("History for", address, ": []")
}

func initDatabase() {
	// Placeholder: Initialize database with genesis data
	fmt.Println("Database initialized successfully!")
}