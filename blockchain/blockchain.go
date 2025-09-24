package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Transaction struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
}

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	Nonce        int64         `json:"nonce"`
}

type Blockchain struct {
	Blocks     []Block
	Difficulty int // número de ceros iniciales requeridos en el hash (simple PoW)
}

func (b *Block) calculateHash() string {
	txBytes, _ := json.Marshal(b.Transactions)
	record := strconv.Itoa(b.Index) + strconv.FormatInt(b.Timestamp, 10) + string(txBytes) + b.PrevHash + strconv.FormatInt(b.Nonce, 10)
	h := sha256.Sum256([]byte(record))
	return hex.EncodeToString(h[:])
}

// mine ejecuta un PoW simple para encontrar un hash con 'Difficulty' ceros iniciales
func (b *Block) mine(difficulty int) {
	prefix := strings.Repeat("0", difficulty)
	for {
		b.Hash = b.calculateHash()
		if strings.HasPrefix(b.Hash, prefix) {
			return
		}
		b.Nonce++
	}
}

// NewGenesisBlock crea el bloque génesis
func NewGenesisBlock(difficulty int) Block {
	gen := Block{
		Index:        0,
		Timestamp:    time.Now().Unix(),
		Transactions: []Transaction{},
		PrevHash:     "",
		Nonce:        0,
	}
	gen.mine(difficulty)
	return gen
}

// NewBlockchain inicializa la blockchain con el génesis
func NewBlockchain(difficulty int) *Blockchain {
	gen := NewGenesisBlock(difficulty)
	return &Blockchain{
		Blocks:     []Block{gen},
		Difficulty: difficulty,
	}
}

// AddBlock crea y mina un nuevo bloque con las transacciones dadas y lo agrega a la cadena
func (bc *Blockchain) AddBlock(transactions []Transaction) {
	prev := bc.Blocks[len(bc.Blocks)-1]
	newBlock := Block{
		Index:        prev.Index + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
		PrevHash:     prev.Hash,
		Nonce:        0,
	}
	newBlock.mine(bc.Difficulty)
	bc.Blocks = append(bc.Blocks, newBlock)
}

// IsValid valida hashes y enlaces PrevHash + PoW
func (bc *Blockchain) IsValid() bool {
	prefix := strings.Repeat("0", bc.Difficulty)
	for i := 1; i < len(bc.Blocks); i++ {
		current := bc.Blocks[i]
		prev := bc.Blocks[i-1]

		// recalcular hash
		if current.calculateHash() != current.Hash {
			return false
		}
		// comprobar enlace
		if current.PrevHash != prev.Hash {
			return false
		}
		// comprobar PoW
		if !strings.HasPrefix(current.Hash, prefix) {
			return false
		}
	}
	// validar genesis PoW también
	if len(bc.Blocks) > 0 {
		gen := bc.Blocks[0]
		if !strings.HasPrefix(gen.Hash, prefix) || gen.calculateHash() != gen.Hash {
			return false
		}
	}
	return true
}

// imprimir cadena (JSON formateado)
func (bc *Blockchain) PrintPretty() {
	out, _ := json.MarshalIndent(bc.Blocks, "", "  ")
	fmt.Println(string(out))
}
