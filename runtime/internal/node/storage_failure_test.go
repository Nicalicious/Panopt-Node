package node

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"panopt.local/coin/internal/core"
)

func testBlock(t *testing.T, n *Node, miner string) core.Block {
	t.Helper()
	previous := n.Blocks[len(n.Blocks)-1]
	b := core.Block{Height: previous.Height + 1, PrevHash: previous.Hash, Timestamp: core.Now() - 1,
		Difficulty: core.ExpectedDifficulty(n.Blocks, n.P), Miner: miner}
	for nonce := uint64(0); ; nonce++ {
		b.Nonce = nonce
		b.Hash = core.BlockHash(b)
		if core.MeetsDifficulty(b.Hash, b.Difficulty) {
			return b
		}
	}
}

func blockSnapshotWrite(t *testing.T, n *Node) {
	t.Helper()
	blocked := filepath.Join(filepath.Dir(n.Path), "blocked-destination")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	n.Path = blocked // Rename of a completed temporary file over a directory must fail.
}

func TestFailedBlockSaveLeavesChainAndRewardUnchanged(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	miner, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	dir := t.TempDir()
	n, err := New(p, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	b := testBlock(t, n, miner.Address)
	blockSnapshotWrite(t, n)
	if fresh, err := n.addBlock(b); err == nil || fresh {
		t.Fatalf("failed save reported accepted block: fresh=%v err=%v", fresh, err)
	}
	if len(n.Blocks) != 1 || n.State.Accounts[miner.Address].Balance != 0 {
		t.Fatal("failed save changed live chain or reward balance")
	}
	reopened, err := New(p, dir, nil)
	if err != nil || len(reopened.Blocks) != 1 {
		t.Fatalf("failed save changed persisted chain: err=%v", err)
	}
}

func TestFailedPeerSyncAndPeerSaveLeaveStateUnchanged(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	miner, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	source, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if fresh, err := source.addBlock(testBlock(t, source, miner.Address)); err != nil || !fresh {
		t.Fatalf("source block: fresh=%v err=%v", fresh, err)
	}
	srv := httptest.NewServer(source.PeerHandler())
	defer srv.Close()
	dir := t.TempDir()
	follower, err := New(p, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	blockSnapshotWrite(t, follower)
	follower.syncPeer(srv.URL)
	if len(follower.Blocks) != 1 || follower.State.Accounts[miner.Address].Balance != 0 {
		t.Fatal("failed peer sync changed live chain or reward balance")
	}
	request := httptest.NewRequest(http.MethodPost, "/api/peers", bytes.NewBufferString(`{"url":"http://127.0.0.1:9999"}`))
	record := httptest.NewRecorder()
	follower.Handler().ServeHTTP(record, request)
	if record.Code != http.StatusBadRequest || len(follower.Peers) != 0 {
		t.Fatalf("failed peer save changed peer list: status=%d peers=%v", record.Code, follower.Peers)
	}
	reopened, err := New(p, dir, nil)
	if err != nil || len(reopened.Blocks) != 1 || len(reopened.Peers) != 0 {
		t.Fatalf("failed sync/peer save changed persisted node: err=%v", err)
	}
}
