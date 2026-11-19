package node

import (
	"crypto/ed25519"
	"encoding/hex"
	"panopt.local/coin/internal/core"
)

type explorerTransferRef struct {
	block  int
	tx     int
	id     string
	sender string
}

// The index is derived from validated blocks and never persisted. Rebuilding
// after a reorganization prevents detached transfers from appearing confirmed.
type explorerIndex struct {
	blockCount int
	tipHash    string
	blocks     map[string]int
	transfers  []explorerTransferRef
	byID       map[string]int
	byAddress  map[string][]int
}

func (n *Node) explorerIndexLocked() *explorerIndex {
	count := len(n.Blocks)
	if count == 0 {
		return &explorerIndex{blocks: make(map[string]int), byID: make(map[string]int), byAddress: make(map[string][]int)}
	}
	index := n.explorer
	if index != nil && index.blockCount == count && index.tipHash == n.Blocks[count-1].Hash {
		return index
	}
	if index == nil || index.blockCount > count || index.blockCount == 0 || n.Blocks[index.blockCount-1].Hash != index.tipHash {
		index = &explorerIndex{blocks: make(map[string]int), byID: make(map[string]int), byAddress: make(map[string][]int)}
	}
	for i := index.blockCount; i < count; i++ {
		block := n.Blocks[i]
		index.blocks[block.Hash] = i
		for j, tx := range block.Transactions {
			pub, err := hex.DecodeString(tx.FromPublicKey)
			if err != nil || len(pub) != ed25519.PublicKeySize {
				continue
			}
			ref := explorerTransferRef{block: i, tx: j, id: core.TxID(tx), sender: core.Address(ed25519.PublicKey(pub))}
			position := len(index.transfers)
			index.transfers = append(index.transfers, ref)
			index.byID[ref.id] = position
			index.byAddress[ref.sender] = append(index.byAddress[ref.sender], position)
			if tx.To != ref.sender {
				index.byAddress[tx.To] = append(index.byAddress[tx.To], position)
			}
		}
	}
	index.blockCount = count
	index.tipHash = n.Blocks[count-1].Hash
	n.explorer = index
	return index
}

type explorerTransfer struct {
	ID            string `json:"txid"`
	Height        uint64 `json:"block_height"`
	BlockHash     string `json:"block_hash"`
	Timestamp     int64  `json:"timestamp"`
	Confirmations int    `json:"confirmations"`
	Sender        string `json:"sender"`
	Recipient     string `json:"recipient"`
	Amount        string `json:"amount_pnpt"`
	Fee           string `json:"fee_pnpt"`
	Nonce         uint64 `json:"nonce"`
	Direction     string `json:"direction,omitempty"`
}

func (n *Node) explorerTransferLocked(ref explorerTransferRef, address string) explorerTransfer {
	block := n.Blocks[ref.block]
	tx := block.Transactions[ref.tx]
	record := explorerTransfer{
		ID: ref.id, Height: block.Height, BlockHash: block.Hash, Timestamp: block.Timestamp,
		Confirmations: len(n.Blocks) - ref.block, Sender: ref.sender, Recipient: tx.To,
		Amount: core.FormatCoins(tx.Amount), Fee: core.FormatCoins(tx.Fee), Nonce: tx.Nonce,
	}
	if address != "" {
		switch {
		case ref.sender == address && tx.To == address:
			record.Direction = "self"
		case ref.sender == address:
			record.Direction = "sent"
		default:
			record.Direction = "received"
		}
	}
	return record
}
