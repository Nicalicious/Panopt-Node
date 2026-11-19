package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"panopt.local/coin/internal/core"
	"testing"
	"time"
)

func TestMineAndPersist(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	dir := t.TempDir()
	n, e := New(p, dir, nil)
	if e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(n.Handler())
	defer srv.Close()
	w, _ := core.NewWallet()
	if e = n.StartMining(w.Address); e != nil {
		t.Fatal(e)
	}
	defer n.StopMining()
	var status struct {
		Height uint64 `json:"height"`
	}
	deadline := time.Now().Add(7 * time.Second)
	for time.Now().Before(deadline) {
		resp, e := http.Get(srv.URL + "/api/status")
		if e != nil {
			t.Fatal(e)
		}
		e = json.NewDecoder(resp.Body).Decode(&status)
		resp.Body.Close()
		if e != nil {
			t.Fatal(e)
		}
		if status.Height > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if status.Height == 0 {
		t.Fatal("miner did not mine a block")
	}
	n.StopMining()
	reopened, e := New(p, dir, nil)
	if e != nil {
		t.Fatal("saved chain failed to reopen", e)
	}
	if reopened.Blocks[len(reopened.Blocks)-1].Height == 0 {
		t.Fatal("lost persisted block")
	}
	if reopened.State.Accounts[w.Address].Balance == 0 {
		t.Fatal("lost mining reward")
	}
}
