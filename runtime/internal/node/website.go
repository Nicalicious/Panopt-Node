package node

import (
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"panopt.local/coin/internal/core"
	"strconv"
	"strings"
)

//go:embed web
var websiteFiles embed.FS

func (n *Node) WebsiteHandler() http.Handler {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(websiteFiles, "web/assets")
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	page := func(w http.ResponseWriter, r *http.Request) {
		content, _ := websiteFiles.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	}
	mux.HandleFunc("GET /{$}", page)
	mux.HandleFunc("GET /explorer/block/{id}", page)
	mux.HandleFunc("GET /explorer/wallet/{id}", page)
	mux.HandleFunc("GET /explorer/transaction/{id}", page)
	mux.HandleFunc("GET /how-to", func(w http.ResponseWriter, r *http.Request) {
		content, _ := websiteFiles.ReadFile("web/how-to.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	})
	mux.HandleFunc("GET /transparency", func(w http.ResponseWriter, r *http.Request) {
		content, _ := websiteFiles.ReadFile("web/transparency.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	})
	mux.HandleFunc("GET /whitepaper", func(w http.ResponseWriter, r *http.Request) {
		content, _ := websiteFiles.ReadFile("web/whitepaper.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	})
	mux.HandleFunc("GET /api/explorer/lookup", func(w http.ResponseWriter, r *http.Request) {
		select {
		case n.publicLookupSlots <- struct{}{}:
			defer func() { <-n.publicLookupSlots }()
			n.lookup(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			sendJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many concurrent lookups; try again shortly."})
		}
	})
	mux.HandleFunc("GET /api/explorer/transfers", func(w http.ResponseWriter, r *http.Request) {
		select {
		case n.publicLookupSlots <- struct{}{}:
			defer func() { <-n.publicLookupSlots }()
			n.lookupTransfers(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			sendJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many concurrent lookups; try again shortly."})
		}
	})
	legacy := n.Handler()
	for _, path := range []string{"/api/status", "/api/blocks", "/api/transactions", "/api/account/{address}"} {
		mux.Handle("GET "+path, legacy)
	}
	limited := publicRateLimit(n, &publicRateLimiter{}, mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		limited.ServeHTTP(w, r)
	})
}

func (n *Node) lookup(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 80 {
		sendJSON(w, 400, map[string]string{"error": "Enter a block height, hash, transaction ID or wallet address."})
		return
	}
	status, payload := n.lookupData(q)
	sendJSON(w, status, payload)
}

// lookupData keeps the chain lock only while reading state. JSON encoding and
// network writes must happen after unlocking so slow public clients cannot
// stall block processing or other node operations.
func (n *Node) lookupData(q string) (int, any) {
	n.mu.Lock()
	defer n.mu.Unlock()
	result := func(kind string, data any) (int, any) { return 200, map[string]any{"kind": kind, "data": data} }
	if core.ValidAddress(q) {
		index := n.explorerIndexLocked()
		account := n.State.Accounts[q]
		return result("account", map[string]any{"address": q, "balance_pnpt": core.FormatCoins(account.Balance), "nonce": account.Nonce, "confirmed_transfers": len(index.byAddress[q])})
	}
	if height, err := strconv.ParseUint(q, 10, 64); err == nil {
		if height < uint64(len(n.Blocks)) {
			return result("block", n.Blocks[height])
		}
		return 404, map[string]string{"error": "Block height is not present on this node."}
	}
	raw, err := hex.DecodeString(q)
	if err != nil || len(raw) != 32 {
		return 400, map[string]string{"error": "Hashes must contain 64 hexadecimal characters."}
	}
	q = strings.ToLower(q)
	index := n.explorerIndexLocked()
	if i, ok := index.blocks[q]; ok {
		return result("block", n.Blocks[i])
	}
	if i, ok := index.byID[q]; ok {
		return result("transaction", n.explorerTransferLocked(index.transfers[i], ""))
	}
	return 404, map[string]string{"error": "No matching confirmed block or transaction on this node."}
}

func (n *Node) lookupTransfers(w http.ResponseWriter, r *http.Request) {
	address := strings.TrimSpace(r.URL.Query().Get("address"))
	if address != "" && !core.ValidAddress(address) {
		sendJSON(w, 400, map[string]string{"error": "Enter a valid PNPT wallet address."})
		return
	}
	before := -1
	if raw := r.URL.Query().Get("before"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			sendJSON(w, 400, map[string]string{"error": "Invalid transfer cursor."})
			return
		}
		before = parsed
	}
	n.mu.Lock()
	index := n.explorerIndexLocked()
	count := len(index.transfers)
	positionAt := func(i int) int { return i }
	if address == "" {
		// The global feed uses the index directly without allocating a copy.
	} else {
		positions := index.byAddress[address]
		count = len(positions)
		positionAt = func(i int) int { return positions[i] }
	}
	if before < 0 {
		before = count
	}
	if before > count {
		n.mu.Unlock()
		sendJSON(w, 400, map[string]string{"error": "Transfer cursor is outside this chain."})
		return
	}
	items := make([]explorerTransfer, 0, 20)
	for i := before - 1; i >= 0 && len(items) < 20; i-- {
		items = append(items, n.explorerTransferLocked(index.transfers[positionAt(i)], address))
	}
	next := before - len(items)
	if next == 0 {
		next = -1
	}
	tip := index.tipHash
	n.mu.Unlock()
	sendJSON(w, 200, map[string]any{"items": items, "next_before": next, "tip_hash": tip})
}
