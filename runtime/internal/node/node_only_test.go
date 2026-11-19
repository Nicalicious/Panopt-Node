package node

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"panopt.local/coin/internal/core"
)

func TestNodeOnlyRelaysAndRestoresWithoutMining(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	miner, _ := core.NewWallet()
	recipient, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	makeNode := func() (*Node, string) {
		dir := t.TempDir()
		n, err := New(p, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		return n, dir
	}
	source, _ := makeNode()
	relay, _ := makeNode()
	follower, followerDir := makeNode()
	sourceServer := httptest.NewServer(source.PeerHandler())
	defer sourceServer.Close()
	relayServer := httptest.NewServer(relay.PeerHandler())
	defer relayServer.Close()
	followerServer := httptest.NewServer(follower.PeerHandler())
	defer followerServer.Close()
	for _, edge := range []struct {
		node *Node
		url  string
	}{{source, relayServer.URL}, {relay, sourceServer.URL}, {relay, followerServer.URL}, {follower, relayServer.URL}} {
		if err := edge.node.addPeer(edge.url); err != nil {
			t.Fatal(err)
		}
	}
	solve := func(block core.Block) core.Block {
		for nonce := uint64(0); ; nonce++ {
			block.Nonce = nonce
			block.Hash = core.BlockHash(block)
			if core.MeetsDifficulty(block.Hash, block.Difficulty) {
				return block
			}
		}
	}
	addAndRelay := func(transactions []core.Transaction, timestamp int64) string {
		source.mu.Lock()
		previous := source.Blocks[len(source.Blocks)-1]
		difficulty := core.ExpectedDifficulty(source.Blocks, p)
		source.mu.Unlock()
		block := solve(core.Block{Height: previous.Height + 1, PrevHash: previous.Hash, Timestamp: timestamp, Difficulty: difficulty, Miner: miner.Address, Transactions: transactions})
		if fresh, err := source.addBlock(block); err != nil || !fresh {
			t.Fatalf("source rejected local block: fresh=%v err=%v", fresh, err)
		}
		source.broadcast("/api/block", block)
		return block.Hash
	}
	waitFor := func(node *Node, height uint64, hash string) {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			node.mu.Lock()
			tip := node.Blocks[len(node.Blocks)-1]
			node.mu.Unlock()
			if tip.Height == height && tip.Hash == hash {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("node did not receive height %d through relay", height)
	}
	first := addAndRelay(nil, core.Now()-2)
	waitFor(relay, 1, first)
	waitFor(follower, 1, first)
	tx := core.Transaction{Network: p.ID, To: recipient.Address, Amount: 100, Fee: core.MinTxFee, Nonce: 1}
	if err := core.Sign(&tx, founder); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(tx)
	response, err := http.Post(sourceServer.URL+"/api/tx", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("source rejected signed transfer: %d", response.StatusCode)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		follower.mu.Lock()
		count := len(follower.Pending)
		follower.mu.Unlock()
		if count == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	follower.mu.Lock()
	pending := len(follower.Pending)
	follower.mu.Unlock()
	if pending != 1 {
		t.Fatal("node-only follower did not receive relayed transfer")
	}
	second := addAndRelay([]core.Transaction{tx}, core.Now()-1)
	waitFor(relay, 2, second)
	waitFor(follower, 2, second)
	for _, node := range []*Node{relay, follower} {
		node.mu.Lock()
		balance := node.State.Accounts[recipient.Address].Balance
		mining := node.Mining
		address := node.minerAddress
		node.mu.Unlock()
		if balance != tx.Amount || mining || address != "" || node.minerBlocks.Load() != 0 {
			t.Fatal("node-only validator changed its miner state or failed to validate the transfer")
		}
	}
	reopened, err := New(p, followerDir, nil)
	if err != nil {
		t.Fatal("node-only follower failed to reopen", err)
	}
	if reopened.Blocks[len(reopened.Blocks)-1].Hash != second || reopened.State.Accounts[recipient.Address].Balance != tx.Amount || reopened.Mining {
		t.Fatal("node-only follower lost its validated chain on restart")
	}
}
