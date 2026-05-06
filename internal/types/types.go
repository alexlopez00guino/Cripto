package types

type Script []byte

type TxInput struct {
	PrevTxID  [32]byte
	PrevIndex uint32
	Signature []byte
	PubKey    []byte
	Sequence  uint32
}

type TxOutput struct {
	Value        uint64
	ScriptPubKey Script
}

type Transaction struct {
	Version  uint32
	Inputs   []TxInput
	Outputs  []TxOutput
	LockTime uint32
}

type BlockHeader struct {
	Version       uint32
	PrevBlockHash [32]byte
	MerkleRoot    [32]byte
	Timestamp     uint64
	Bits          uint32
	Nonce         uint64
	Height        uint32
}

type Block struct {
	Header       BlockHeader
	Transactions []Transaction
}

type UTXO struct {
	TxID   [32]byte
	Index  uint32
	Output TxOutput
	Height uint32
	Spent  bool
}

type MerkleProof struct {
	LeafHash [32]byte
	Index    uint32
	Branch   [][]byte
}
