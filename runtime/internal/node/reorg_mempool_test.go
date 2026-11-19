package node

import (
	"net/http/httptest"
	"testing"

	"panopt.local/coin/internal/core"
)

func mineReorgBlock(t *testing.T, n *Node, miner string, txs []core.Transaction) {
	t.Helper()
	previous := n.Blocks[len(n.Blocks)-1]
	timestamp := core.Now() - 5
	if timestamp <= previous.Timestamp {
		timestamp = previous.Timestamp + 1
	}
	block := core.Block{Height: previous.Height + 1, PrevHash: previous.Hash, Timestamp: timestamp,
		Difficulty: core.ExpectedDifficulty(n.Blocks, n.P), Miner: miner, Transactions: txs}
	for nonce := uint64(0); ; nonce++ {
		block.Nonce = nonce
		block.Hash = core.BlockHash(block)
		if core.MeetsDifficulty(block.Hash, block.Difficulty) {
			break
		}
	}
	if fresh, err := n.addBlock(block); err != nil || !fresh {
		t.Fatalf("mined block rejected: fresh=%v err=%v", fresh, err)
	}
}

func TestReorgRequeuesOnlyValidDetachedTransfer(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		name := "nonconflicting"
		if conflict {
			name = "conflicting"
		}
		t.Run(name, func(t *testing.T) {
			p, _ := core.ProfileFor("local")
			founder, _ := core.NewWallet()
			miner, _ := core.NewWallet()
			oldRecipient, _ := core.NewWallet()
			newRecipient, _ := core.NewWallet()
			p.FounderAddress = founder.Address
			oldNode, err := New(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			newNode, err := New(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			oldTx := core.Transaction{Network: p.ID, To: oldRecipient.Address, Amount: 100,
				Fee: core.MinTxFee, Nonce: 1}
			if err := core.Sign(&oldTx, founder); err != nil {
				t.Fatal(err)
			}
			mineReorgBlock(t, oldNode, miner.Address, []core.Transaction{oldTx})
			var competing []core.Transaction
			if conflict {
				newTx := core.Transaction{Network: p.ID, To: newRecipient.Address, Amount: 100,
					Fee: core.MinTxFee, Nonce: 1}
				if err := core.Sign(&newTx, founder); err != nil {
					t.Fatal(err)
				}
				competing = []core.Transaction{newTx}
			}
			mineReorgBlock(t, newNode, miner.Address, competing)
			mineReorgBlock(t, newNode, miner.Address, nil)
			srv := httptest.NewServer(newNode.PeerHandler())
			defer srv.Close()
			oldNode.syncPeer(srv.URL)
			if len(oldNode.Blocks) != 3 || oldNode.Blocks[2].Hash != newNode.Blocks[2].Hash {
				t.Fatal("shorter branch did not adopt stronger peer chain")
			}
			if conflict {
				if len(oldNode.Pending) != 0 {
					t.Fatal("detached conflicting spend remained pending")
				}
				return
			}
			if len(oldNode.Pending) != 1 || core.TxID(oldNode.Pending[0]) != core.TxID(oldTx) {
				t.Fatal("valid detached transfer was lost")
			}
			mineReorgBlock(t, oldNode, miner.Address, oldNode.Pending)
			if len(oldNode.Pending) != 0 || oldNode.State.Accounts[oldRecipient.Address].Balance != oldTx.Amount {
				t.Fatal("requeued transfer did not reconfirm")
			}
		})
	}
}
