package node

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"panopt.local/coin/internal/core"
)

func TestBoundedJSONRequiresOneCompleteDocument(t *testing.T) {
	for _, test := range []struct {
		name   string
		body   string
		limit  int64
		strict bool
		valid  bool
	}{
		{"one document", `{"value":1}`, 11, true, true},
		{"trailing spaces at limit", `{"value":1} `, 12, true, true},
		{"body exceeds limit", `{"value":1}  `, 12, true, false},
		{"second document", `{"value":1}{"value":2}`, 32, true, false},
		{"trailing garbage", `{"value":1}x`, 32, true, false},
		{"unknown field", `{"value":1,"extra":2}`, 32, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var value struct {
				Value int `json:"value"`
			}
			err := decodeBoundedJSON(strings.NewReader(test.body), test.limit, &value, test.strict)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%v err=%v", test.valid, err)
			}
		})
	}
}

func TestPeerRejectsOversizedAndTrailingBlockBody(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	miner, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	block, err := json.Marshal(testBlock(t, n, miner.Address))
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range [][]byte{
		append(bytes.Clone(block), []byte(`{}`)...),
		append(bytes.Clone(block), bytes.Repeat([]byte(" "), 2_000_001)...),
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/block", bytes.NewReader(body))
		n.PeerHandler().ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest || len(n.Blocks) != 1 {
			t.Fatalf("malformed peer block: status=%d blocks=%d", response.Code, len(n.Blocks))
		}
	}
}

func TestPeerSyncRejectsTrailingChainDocument(t *testing.T) {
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
	follower, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	chain, err := json.Marshal(source.Blocks)
	if err != nil {
		t.Fatal(err)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(chain)
		_, _ = w.Write([]byte(`{}`))
	}))
	follower.syncPeer(bad.URL)
	bad.Close()
	if len(follower.Blocks) != 1 {
		t.Fatal("accepted chain with trailing document")
	}
	good := httptest.NewServer(source.PeerHandler())
	defer good.Close()
	follower.syncPeer(good.URL)
	if len(follower.Blocks) != 2 || follower.Blocks[1].Hash != source.Blocks[1].Hash {
		t.Fatal("rejected valid peer chain")
	}
}
