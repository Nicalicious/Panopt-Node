package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"panopt.local/coin/internal/core"
)

func TestWebsiteAndLookup(t *testing.T) {
	p, _ := core.ProfileFor("local")
	w, _ := core.NewWallet()
	p.FounderAddress = w.Address
	dir := t.TempDir()
	n, err := New(p, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "visitors")); !os.IsNotExist(err) {
		t.Fatalf("node created persistent visitor data: %v", err)
	}
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/", 200}, {"/transparency", 200}, {"/whitepaper", 200}, {"/how-to", 200}, {"/assets/site.css", 200}, {"/assets/site-polish.css", 200}, {"/assets/live-dashboard.css", 200}, {"/assets/site.js", 200},
		{"/assets/transparency.css", 200}, {"/assets/transparency.js", 200}, {"/assets/coin.png", 200},
		{"/assets/favicon.ico", 200}, {"/assets/favicon.png", 200}, {"/assets/panopt_mark.png", 200},
		{"/assets/network.png", 200}, {"/assets/mining.png", 200}, {"/assets/explorer.png", 200},
		{"/assets/security_transparency.png", 200}, {"/assets/monetary_policy.png", 200},
		{"/assets/roadmap.png", 200}, {"/assets/downloads.png", 200}, {"/assets/get_started.png", 200},
		{"/api/explorer/lookup?q=0", 200}, {"/api/explorer/lookup?q=" + core.Genesis(p).Hash, 200},
		{"/api/explorer/lookup?q=" + w.Address, 200}, {"/api/explorer/lookup?q=99999", 404},
		{"/api/explorer/lookup?q=bad", 400}, {"/api/explorer/lookup", 400},
		{"/api/explorer/transfers", 200}, {"/api/explorer/transfers?address=bad", 400},
		{"/explorer/block/0", 200}, {"/explorer/wallet/" + w.Address, 200},
		{"/explorer/transaction/" + core.Genesis(p).Hash, 200},
		{"/assets/explorer.js", 200},
		{"/api/chain", 404}, {"/api/peers", 404}, {"/api/visitors", 404}, {"/missing", 404},
	} {
		response := httptest.NewRecorder()
		n.PublicHandler().ServeHTTP(response, httptest.NewRequest("GET", test.path, nil))
		if response.Code != test.status {
			t.Fatalf("%s: got %d want %d", test.path, response.Code, test.status)
		}
		if !strings.Contains(response.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatal("missing CSP")
		}
	}
	page := httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(page, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(page.Body.String(), "Unique visitor IPs") {
		t.Fatal("public page still advertises visitor tracking")
	}
	page = httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(page, httptest.NewRequest("GET", "/transparency", nil))
	for _, statement := range []string{"Security &amp; Transparency", "No independent audit", "experimental", "1fd55f75486c057e5fb21c1258c6a9c577814d20ebe7ec277820a192615d52ad"} {
		if !strings.Contains(page.Body.String(), statement) {
			t.Fatalf("transparency page omits %q", statement)
		}
	}
	if strings.Contains(page.Body.String(), "latest 1,000 blocks") || strings.Contains(page.Body.String(), "many visitors appear as one") {
		t.Fatal("transparency page still describes superseded explorer limits")
	}
	page = httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(page, httptest.NewRequest("GET", "/whitepaper", nil))
	for _, statement := range []string{"PUBLIC WORKING PAPER", "transparent transfers", "25 million PNPT", "not enforced by the live lab", "No current test coin"} {
		if !strings.Contains(page.Body.String(), statement) {
			t.Fatalf("working paper omits %q", statement)
		}
	}
	response := httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(response, httptest.NewRequest("GET", "/api/explorer/lookup?q="+w.Address, nil))
	var result struct {
		Kind string
		Data struct {
			Balance string `json:"balance_pnpt"`
		}
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Kind != "account" || result.Data.Balance != "1000000.00000000" {
		t.Fatal("incorrect founder result")
	}
}

func TestPublicMiningAccountingAtGenesis(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(w, httptest.NewRequest("GET", "/api/status", nil))
	var status struct {
		Issued    string `json:"issued"`
		Founder   string `json:"founder_allocation"`
		Mined     string `json:"mined_total"`
		Blocks24h int    `json:"blocks_last_24h"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Issued != "1000000.00000000" || status.Founder != status.Issued || status.Mined != "0.00000000" || status.Blocks24h != 0 {
		t.Fatalf("genesis supply incorrectly reported as mined: %+v", status)
	}
	w = httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(w, httptest.NewRequest("GET", "/api/transactions", nil))
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("unexpected transactions: %s", w.Body.String())
	}
}

func TestPublicLookupFindsOldBlocksAndRebuildsAfterReorg(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// These synthetic blocks exercise the read-only index, not consensus.
	for i := 1; i <= 1001; i++ {
		n.Blocks = append(n.Blocks, core.Block{Height: uint64(i), Hash: core.Hash(i)})
	}
	if status, _ := n.lookupData(n.Blocks[1].Hash); status != 200 {
		t.Fatal("old block hash was not indexed")
	}
	oldHash := n.Blocks[1].Hash
	n.Blocks[1].Hash = core.Hash("replacement-old-block")
	n.Blocks[len(n.Blocks)-1].Hash = core.Hash("replacement-tip")
	if status, _ := n.lookupData(oldHash); status != 404 {
		t.Fatal("detached block remained in the explorer index")
	}
	if status, _ := n.lookupData(n.Blocks[1].Hash); status != 200 {
		t.Fatal("replacement block was not indexed")
	}
	if status, _ := n.lookupData("1"); status != 200 {
		t.Fatal("older block must remain accessible by height")
	}
}

func TestConfirmedTransferHistoryAndReorg(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	recipient, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	tx := core.Transaction{Network: p.Name, FromPublicKey: founder.PublicKey, To: recipient.Address, Amount: 100000000, Fee: 1000, Nonce: 1}
	id := core.TxID(tx)
	n.Blocks = append(n.Blocks, core.Block{Height: 1, Hash: core.Hash("confirmed-transfer"), Timestamp: 1700000000, Transactions: []core.Transaction{tx}})
	for i := 2; i <= 1002; i++ {
		n.Blocks = append(n.Blocks, core.Block{Height: uint64(i), Hash: core.Hash(i)})
	}
	status, payload := n.lookupData(id)
	if status != 200 {
		t.Fatalf("old confirmed transaction was not found: %v", payload)
	}
	response := httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(response, httptest.NewRequest("GET", "/api/explorer/transfers?address="+recipient.Address, nil))
	if response.Code != 200 {
		t.Fatalf("wallet history returned %d: %s", response.Code, response.Body.String())
	}
	var history struct {
		Items []explorerTransfer `json:"items"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Items) != 1 || history.Items[0].ID != id || history.Items[0].Direction != "received" || history.Items[0].Confirmations != 1002 {
		t.Fatalf("wrong confirmed wallet history: %+v", history.Items)
	}
	n.Blocks[1].Transactions = nil
	n.Blocks[len(n.Blocks)-1].Hash = core.Hash("reorganized-tip")
	if status, _ := n.lookupData(id); status != 404 {
		t.Fatal("detached transfer remained confirmed")
	}
	response = httptest.NewRecorder()
	n.PublicHandler().ServeHTTP(response, httptest.NewRequest("GET", "/api/explorer/transfers?address="+recipient.Address, nil))
	if err := json.Unmarshal(response.Body.Bytes(), &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Items) != 0 {
		t.Fatal("detached transfer remained in wallet history")
	}
}

func TestExplorerTransferPagination(t *testing.T) {
	p, _ := core.ProfileFor("local")
	sender, _ := core.NewWallet()
	recipient, _ := core.NewWallet()
	p.FounderAddress = sender.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	transactions := make([]core.Transaction, 21)
	for i := range transactions {
		transactions[i] = core.Transaction{Network: p.Name, FromPublicKey: sender.PublicKey, To: recipient.Address, Amount: 100, Nonce: uint64(i + 1)}
	}
	n.Blocks = append(n.Blocks, core.Block{Height: 1, Hash: core.Hash("transfer-page"), Transactions: transactions})
	read := func(path string) struct {
		Items      []explorerTransfer `json:"items"`
		NextBefore int                `json:"next_before"`
	} {
		response := httptest.NewRecorder()
		n.PublicHandler().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 200 {
			t.Fatalf("%s returned %d: %s", path, response.Code, response.Body.String())
		}
		var page struct {
			Items      []explorerTransfer `json:"items"`
			NextBefore int                `json:"next_before"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		return page
	}
	first := read("/api/explorer/transfers")
	if len(first.Items) != 20 || first.NextBefore != 1 || first.Items[0].ID != core.TxID(transactions[20]) {
		t.Fatalf("wrong first transfer page: %+v", first)
	}
	last := read("/api/explorer/transfers?before=1")
	if len(last.Items) != 1 || last.NextBefore != -1 || last.Items[0].ID != core.TxID(transactions[0]) {
		t.Fatalf("wrong final transfer page: %+v", last)
	}
}

func TestPublicLookupConcurrencyLimit(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := n.PublicHandler()
	n.mu.Lock()
	locked := true
	defer func() {
		if locked {
			n.mu.Unlock()
		}
	}()
	done := make(chan struct{}, cap(n.publicLookupSlots))
	for i := 0; i < cap(n.publicLookupSlots); i++ {
		go func() {
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/explorer/lookup?q=0", nil))
			done <- struct{}{}
		}()
	}
	deadline := time.After(2 * time.Second)
	for len(n.publicLookupSlots) < cap(n.publicLookupSlots) {
		select {
		case <-deadline:
			t.Fatal("concurrent lookups did not reach the limit")
		case <-time.After(time.Millisecond):
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/explorer/lookup?q=0", nil))
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") != "1" {
		t.Fatalf("saturated lookup returned %d with Retry-After %q", w.Code, w.Header().Get("Retry-After"))
	}
	n.mu.Unlock()
	locked = false
	for i := 0; i < cap(n.publicLookupSlots); i++ {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("lookup remained blocked after the chain lock was released")
		}
	}
}

type blockingResponseWriter struct {
	header  http.Header
	entered chan struct{}
	release chan struct{}
}

func (w *blockingResponseWriter) Header() http.Header { return w.header }
func (w *blockingResponseWriter) WriteHeader(int)     {}
func (w *blockingResponseWriter) Write(p []byte) (int, error) {
	close(w.entered)
	<-w.release
	return len(p), nil
}

func TestSlowPublicClientDoesNotHoldChainLock(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/explorer/lookup?q=0", "/api/status", "/api/blocks", "/api/transactions"} {
		t.Run(path, func(t *testing.T) {
			w := &blockingResponseWriter{header: make(http.Header), entered: make(chan struct{}), release: make(chan struct{})}
			done := make(chan struct{})
			go func() {
				n.PublicHandler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
				close(done)
			}()
			select {
			case <-w.entered:
			case <-time.After(2 * time.Second):
				t.Fatal("request did not reach the response writer")
			}
			lockAcquired := make(chan struct{})
			go func() {
				n.mu.Lock()
				n.mu.Unlock()
				close(lockAcquired)
			}()
			select {
			case <-lockAcquired:
			case <-time.After(2 * time.Second):
				close(w.release)
				<-done
				t.Fatal("a slow public response held the chain lock")
			}
			close(w.release)
			<-done
		})
	}
}
