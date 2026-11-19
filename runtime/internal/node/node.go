package node

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"panopt.local/coin/internal/core"
)

//go:embed favicon.png
var favicon []byte

type Node struct {
	mu                sync.Mutex
	P                 core.Profile
	Blocks            []core.Block
	State             core.State
	Pending           []core.Transaction
	Peers             []string
	Path              string
	Mining            bool
	minerAddress      string
	minerCancel       context.CancelFunc
	minerSettings     MinerSettings
	minerSettingsPath string
	minerHashes       atomic.Uint64
	minerBlocks       atomic.Uint64
	publicLookupSlots chan struct{}
	explorer          *explorerIndex
	client            *http.Client
	trustedProxies    []netip.Prefix
}
type persisted struct {
	Network string       `json:"network"`
	Blocks  []core.Block `json:"blocks"`
	Peers   []string     `json:"peers"`
}

func New(p core.Profile, dir string, peers []string) (*Node, error) {
	if !core.ValidAddress(p.FounderAddress) {
		return nil, errors.New("missing valid founder address in genesis configuration")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	n := &Node{P: p, Path: filepath.Join(dir, "chain.json"), minerSettingsPath: filepath.Join(dir, "miner-settings.json"), minerSettings: MinerSettings{CPUPercent: 35}, State: core.GenesisState(p), Blocks: []core.Block{core.Genesis(p)}, Peers: []string{}, Pending: []core.Transaction{}, publicLookupSlots: make(chan struct{}, 8), client: &http.Client{Timeout: 6 * time.Second}}
	data, e := os.ReadFile(n.Path)
	if e == nil {
		var d persisted
		if e = json.Unmarshal(data, &d); e != nil {
			return nil, fmt.Errorf("invalid saved data: %w", e)
		}
		if d.Network != p.ID {
			return nil, errors.New("saved chain belongs to a different network")
		}
		st, e := core.VerifyChain(d.Blocks, p, core.Now())
		if e != nil {
			return nil, fmt.Errorf("saved chain failed validation: %w", e)
		}
		n.Blocks = d.Blocks
		n.State = st
		n.Peers = d.Peers
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	for _, peer := range peers {
		_ = n.addPeer(peer)
	}
	if e = n.loadMinerSettings(); e != nil {
		return nil, e
	}
	if e = n.save(); e != nil {
		return nil, e
	}
	return n, nil
}
func (n *Node) save() error {
	return n.saveSnapshot(n.Blocks, n.Peers)
}
func (n *Node) saveSnapshot(blocks []core.Block, peers []string) error {
	b, e := json.MarshalIndent(persisted{n.P.ID, blocks, peers}, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(n.Path), ".chain-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), n.Path)
}
func (n *Node) addPeer(peer string) error {
	u, e := url.Parse(strings.TrimRight(peer, "/"))
	if e != nil || u.Scheme != "http" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" {
		return errors.New("peer must be an http://host:port URL")
	}
	peer = strings.TrimRight(peer, "/")
	for _, known := range n.Peers {
		if known == peer {
			return nil
		}
	}
	if len(n.Peers) >= 32 {
		return errors.New("maximum 32 peers")
	}
	n.Peers = append(n.Peers, peer)
	return nil
}
func sendJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, status int, e error) {
	sendJSON(w, status, map[string]string{"error": e.Error()})
}
func decodeLimited(r *http.Request, out any) error {
	defer r.Body.Close()
	return decodeBoundedJSON(r.Body, 2_000_000, out, true)
}
func (n *Node) addTx(t core.Transaction) (bool, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	id := core.TxID(t)
	for _, old := range n.Pending {
		if core.TxID(old) == id {
			return false, nil
		}
	}
	if len(n.Pending) >= core.MaxTxPerBlock {
		return false, errors.New("mempool full")
	}
	s := core.CloneState(n.State)
	for _, old := range n.Pending {
		if _, e := core.ApplyTx(&s, old, n.P); e != nil {
			return false, fmt.Errorf("existing mempool invalid: %w", e)
		}
	}
	if _, e := core.ApplyTx(&s, t, n.P); e != nil {
		return false, e
	}
	n.Pending = append(n.Pending, t)
	return true, nil
}
func (n *Node) pruneMempool() {
	s := core.CloneState(n.State)
	var remaining []core.Transaction
	for _, t := range n.Pending {
		if _, e := core.ApplyTx(&s, t, n.P); e == nil {
			remaining = append(remaining, t)
		}
	}
	n.Pending = remaining
}
func (n *Node) addBlock(b core.Block) (bool, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if b.Height <= n.Blocks[len(n.Blocks)-1].Height {
		for _, old := range n.Blocks {
			if old.Hash == b.Hash {
				return false, nil
			}
		}
		return false, errors.New("older or competing block: synchronizing is required")
	}
	s, e := core.ValidateBlock(n.Blocks, n.State, b, n.P, core.Now())
	if e != nil {
		return false, e
	}
	blocks := append(append([]core.Block(nil), n.Blocks...), b)
	if e = n.saveSnapshot(blocks, n.Peers); e != nil {
		log.Printf("CRITICAL: failed to persist block %d: %v", b.Height, e)
		return false, e
	}
	n.Blocks = blocks
	n.State = s
	n.pruneMempool()
	return true, nil
}
func (n *Node) broadcast(path string, v any) {
	n.mu.Lock()
	peers := append([]string(nil), n.Peers...)
	n.mu.Unlock()
	raw, _ := json.Marshal(v)
	for _, peer := range peers {
		go func(peer string) {
			req, e := http.NewRequest(http.MethodPost, peer+path, bytes.NewReader(raw))
			if e != nil {
				return
			}
			req.Header.Set("Content-Type", "application/json")
			resp, e := n.client.Do(req)
			if e == nil {
				_ = resp.Body.Close()
			}
		}(peer)
	}
}
func (n *Node) syncPeer(peer string) {
	resp, e := n.client.Get(peer + "/api/chain")
	if e != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return
	}
	var received []core.Block
	if e = decodeBoundedJSON(resp.Body, 50<<20, &received, false); e != nil {
		return
	}
	if len(received) > 100_000 {
		return
	}
	n.mu.Lock()
	if core.TotalWork(received).Cmp(core.TotalWork(n.Blocks)) <= 0 {
		n.mu.Unlock()
		return
	}
	n.mu.Unlock()
	st, e := core.VerifyChain(received, n.P, core.Now())
	if e != nil {
		log.Printf("rejected peer %s chain: %v", peer, e)
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if core.TotalWork(received).Cmp(core.TotalWork(n.Blocks)) <= 0 {
		return
	}
	if e = n.saveSnapshot(received, n.Peers); e != nil {
		log.Printf("failed to save synced chain: %v", e)
		return
	}
	n.Pending = reconcileReorgPending(n.Blocks, received, n.Pending, st, n.P)
	n.Blocks = received
	n.State = st
	log.Printf("adopted verified peer chain, height=%d", received[len(received)-1].Height)
}
func (n *Node) RunPeerSync(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		n.mu.Lock()
		peers := append([]string(nil), n.Peers...)
		n.mu.Unlock()
		for _, p := range peers {
			n.syncPeer(p)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (n *Node) StartMining(address string) error {
	if !core.ValidAddress(address) {
		return errors.New("invalid mining address")
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.Mining {
		return errors.New("miner already active")
	}
	settings := n.minerSettings
	settings.Address = address
	settings.AutoStart = true
	if e := n.saveMinerSettings(settings); e != nil {
		return e
	}
	n.minerSettings = settings
	ctx, cancel := context.WithCancel(context.Background())
	n.Mining = true
	n.minerAddress = address
	n.minerCancel = cancel
	go n.mine(ctx, address)
	return nil
}
func (n *Node) StopMining() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.minerCancel != nil {
		n.minerCancel()
	}
	// The worker clears Mining only after it has actually exited.
	// This prevents overlapping workers during stop/start races.
}
func (n *Node) mine(ctx context.Context, address string) {
	defer func() { n.mu.Lock(); n.Mining = false; n.minerCancel = nil; n.mu.Unlock() }()
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		n.mu.Lock()
		blocks := append([]core.Block(nil), n.Blocks...)
		pending := append([]core.Transaction(nil), n.Pending...)
		prev := blocks[len(blocks)-1]
		n.mu.Unlock()
		// The timestamp must advance, but PoW and retargeting set the cadence.
		eligible := prev.Timestamp + 1
		for core.Now() < eligible {
			wait := time.Until(time.Unix(eligible, 0))
			if wait < 0 {
				break
			}
			if wait > time.Second {
				wait = time.Second
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
		b := core.Block{Height: prev.Height + 1, PrevHash: prev.Hash, Timestamp: core.Now(), Difficulty: core.ExpectedDifficulty(blocks, n.P), Miner: address, Transactions: pending}
		windowStart := time.Now()
		for nonce := uint64(0); ; nonce++ {
			if nonce%256 == 0 {
				select {
				case <-ctx.Done():
					return
				default:
				}
				n.mu.Lock()
				changed := n.Blocks[len(n.Blocks)-1].Hash != prev.Hash
				cpuPercent := n.minerSettings.CPUPercent
				n.mu.Unlock()
				if changed {
					break
				}
				if now := core.Now(); now > b.Timestamp {
					b.Timestamp = now
				}
				if !throttleMiner(ctx, &windowStart, cpuPercent) {
					return
				}
			}
			b.Nonce = nonce
			b.Hash = core.BlockHash(b)
			n.minerHashes.Add(1)
			if core.MeetsDifficulty(b.Hash, b.Difficulty) {
				fresh, e := n.addBlock(b)
				if e == nil && fresh {
					n.minerBlocks.Add(1)
					log.Printf("mined block %d (reward %s PNPT)", b.Height, core.FormatCoins(core.RewardAt(b.Height)))
					n.broadcast("/api/block", b)
				}
				break
			}
		}
	}
}
func (n *Node) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		tip := n.Blocks[len(n.Blocks)-1]
		var minedToday uint64
		var blocksToday int
		cutoff := core.Now() - 86400
		for i := len(n.Blocks) - 1; i > 0 && n.Blocks[i].Timestamp >= cutoff; i-- {
			blocksToday++
			minedToday += core.RewardAt(n.Blocks[i].Height)
		}
		status := map[string]any{"network": n.P.ID, "height": tip.Height, "tip_hash": tip.Hash, "blocks": len(n.Blocks), "next_difficulty_bits": core.ExpectedDifficulty(n.Blocks, n.P), "next_reward": core.FormatCoins(core.RewardAt(tip.Height + 1)), "annual_mining_issuance": core.FormatCoins(core.FirstAnnualEmission), "initial_ceiling": core.FormatCoins(core.InitialCeiling), "genesis_hash": n.Blocks[0].Hash, "founder_address": n.P.FounderAddress, "founder_allocation": core.FormatCoins(core.FounderAllocation), "current_ceiling": core.FormatCoins(core.CeilingAt(tip.Height)), "issued": core.FormatCoins(n.State.Issued), "mined_total": core.FormatCoins(n.State.Issued - core.FounderAllocation), "mined_last_24h": core.FormatCoins(minedToday), "blocks_last_24h": blocksToday, "last_block_timestamp": tip.Timestamp, "miner_address": n.minerAddress, "miner_cpu_percent": n.minerSettings.CPUPercent, "miner_auto_start": n.minerSettings.AutoStart, "miner_hashes_total": n.minerHashes.Load(), "miner_blocks_found": n.minerBlocks.Load(), "burned": core.FormatCoins(n.State.Burned), "circulating": core.FormatCoins(n.State.Issued - n.State.Burned), "pending_transactions": len(n.Pending), "mining": n.Mining, "peer_count": len(n.Peers), "target_block_seconds": n.P.TargetBlockSeconds}
		n.mu.Unlock()
		sendJSON(w, 200, status)
	})
	m.HandleFunc("GET /api/chain", func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		defer n.mu.Unlock()
		sendJSON(w, 200, n.Blocks)
	})
	m.HandleFunc("GET /api/blocks", func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		start := len(n.Blocks) - 30
		if start < 0 {
			start = 0
		}
		blocks := append([]core.Block(nil), n.Blocks[start:]...)
		n.mu.Unlock()
		sendJSON(w, 200, blocks)
	})
	m.HandleFunc("GET /api/transactions", func(w http.ResponseWriter, r *http.Request) {
		type recentTransaction struct {
			ID        string `json:"txid"`
			Height    uint64 `json:"block_height"`
			Timestamp int64  `json:"timestamp"`
			Recipient string `json:"recipient"`
			Amount    string `json:"amount_pnpt"`
			Fee       string `json:"fee_pnpt"`
		}
		txs := make([]recentTransaction, 0, 20)
		n.mu.Lock()
		for i := len(n.Blocks) - 1; i > 0 && i >= len(n.Blocks)-1000 && len(txs) < 20; i-- {
			block := n.Blocks[i]
			for j := len(block.Transactions) - 1; j >= 0 && len(txs) < 20; j-- {
				tx := block.Transactions[j]
				txs = append(txs, recentTransaction{core.TxID(tx), block.Height, block.Timestamp, tx.To, core.FormatCoins(tx.Amount), core.FormatCoins(tx.Fee)})
			}
		}
		n.mu.Unlock()
		sendJSON(w, 200, txs)
	})
	m.HandleFunc("GET /api/account/{address}", func(w http.ResponseWriter, r *http.Request) {
		addr := r.PathValue("address")
		if !core.ValidAddress(addr) {
			problem(w, 400, errors.New("invalid address"))
			return
		}
		n.mu.Lock()
		a := n.State.Accounts[addr]
		n.mu.Unlock()
		sendJSON(w, 200, map[string]any{"address": addr, "balance": core.FormatCoins(a.Balance), "balance_atoms": a.Balance, "nonce": a.Nonce})
	})
	m.HandleFunc("GET /api/mempool", func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		defer n.mu.Unlock()
		sendJSON(w, 200, n.Pending)
	})
	m.HandleFunc("GET /api/peers", func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		defer n.mu.Unlock()
		sendJSON(w, 200, n.Peers)
	})
	m.HandleFunc("POST /api/peers", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			URL string `json:"url"`
		}
		if e := decodeLimited(r, &x); e != nil {
			problem(w, 400, e)
			return
		}
		n.mu.Lock()
		previousPeers := append([]string(nil), n.Peers...)
		e := n.addPeer(x.URL)
		if e == nil {
			e = n.save()
			if e != nil {
				n.Peers = previousPeers
			}
		}
		n.mu.Unlock()
		if e != nil {
			problem(w, 400, e)
			return
		}
		sendJSON(w, 200, map[string]string{"status": "peer added"})
	})
	m.HandleFunc("POST /api/tx", func(w http.ResponseWriter, r *http.Request) {
		var t core.Transaction
		if e := decodeLimited(r, &t); e != nil {
			problem(w, 400, e)
			return
		}
		fresh, e := n.addTx(t)
		if e != nil {
			problem(w, 400, e)
			return
		}
		if fresh {
			n.broadcast("/api/tx", t)
		}
		sendJSON(w, 200, map[string]any{"txid": core.TxID(t), "accepted": fresh})
	})
	m.HandleFunc("POST /api/block", func(w http.ResponseWriter, r *http.Request) {
		var b core.Block
		if e := decodeLimited(r, &b); e != nil {
			problem(w, 400, e)
			return
		}
		fresh, e := n.addBlock(b)
		if e != nil {
			problem(w, 400, e)
			return
		}
		if fresh {
			n.broadcast("/api/block", b)
		}
		sendJSON(w, 200, map[string]any{"accepted": fresh, "height": b.Height})
	})
	m.HandleFunc("POST /api/mining/start", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			Address string `json:"address"`
		}
		if e := decodeLimited(r, &x); e != nil {
			problem(w, 400, e)
			return
		}
		if e := n.StartMining(x.Address); e != nil {
			problem(w, 400, e)
			return
		}
		sendJSON(w, 200, map[string]string{"status": "mining started"})
	})
	m.HandleFunc("POST /api/mining/stop", func(w http.ResponseWriter, r *http.Request) {
		if e := n.PauseMining(); e != nil {
			problem(w, 500, e)
			return
		}
		sendJSON(w, 200, map[string]string{"status": "mining stopping"})
	})
	m.HandleFunc("POST /api/mining/config", func(w http.ResponseWriter, r *http.Request) {
		var settings MinerSettings
		if e := decodeLimited(r, &settings); e != nil {
			problem(w, 400, e)
			return
		}
		if e := n.ConfigureMining(settings); e != nil {
			problem(w, 400, e)
			return
		}
		sendJSON(w, 200, map[string]string{"status": "miner settings saved"})
	})
	m.HandleFunc("GET /favicon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(favicon)
	})
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, explorerHTML)
	})
	return m
}

// Static page is a read-only explorer. No third-party CDNs or JavaScript libraries.
var explorerHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Panopt • Testnet Explorer</title><link rel="icon" href="/favicon.png"><style>body{margin:0;background:#09141a;color:#e6ecef;font:16px system-ui,Arial}main{max-width:1040px;margin:auto;padding:30px}h1{color:#ffa344;font-size:32px}small,.muted{color:#8ca4ac}.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px}.tile,table{background:#10252e;border:1px solid #244350;border-radius:12px;padding:16px}strong{display:block;font-size:21px;margin-top:9px;word-break:break-word}table{width:100%;border-collapse:collapse;padding:0;overflow:hidden}td,th{padding:12px 8px;border-bottom:1px solid #244350;text-align:left;font-size:13px}code{font-size:11px;overflow-wrap:anywhere}input,button{padding:11px;background:#193440;color:#fff;border:1px solid #46616d;border-radius:6px}input{width:65%;max-width:580px}button{cursor:pointer}a{color:#ffb65f}.note{padding:12px;border-left:3px solid #ffad4e;background:#152833}</style></head><body><main><h1><img src="/favicon.png" width="44" height="44" alt="Panopt coin icon" style="vertical-align:middle;border-radius:50%"> PANOPT <small> / TESTNET</small></h1><p class="note">Independent experimental Proof-of-Work blockchain. Not public-mainnet software. Transparent transactions; NO confidentiality or financial security guarantee.</p><div class="stats" id="stats"></div><h2>Account Lookup</h2><input id="addr" placeholder="pnpt1..." aria-label="Wallet address"> <button onclick="lookup()">Check balance</button><p id="balance"></p><h2>Latest Blocks</h2><table><thead><tr><th>Height</th><th>Block Hash</th><th>Miner</th><th>Txs</th></tr></thead><tbody id="blocks"></tbody></table><p class="muted">Automatically refreshes every 5 seconds. Each node independently validates its chain.</p></main><script>
async function refresh(){try{const s=await(await fetch('/api/status')).json();const f=['network','height','next_reward','circulating','issued','burned','current_ceiling','pending_transactions','peer_count','mining'];document.getElementById('stats').innerHTML=f.map(k=>'<div class="tile"><small>'+k.replaceAll('_',' ')+'</small><strong>'+String(s[k])+'</strong></div>').join('');const bs=await(await fetch('/api/blocks')).json();document.getElementById('blocks').replaceChildren(...bs.slice().reverse().map(b=>{const tr=document.createElement('tr');[b.height,b.hash,b.miner,b.transactions.length].forEach(v=>{const td=document.createElement('td');td.textContent=String(v);tr.appendChild(td)});return tr}));}catch(e){document.getElementById('balance').textContent='Cannot contact node: '+e.message}}
async function lookup(){try{const a=document.getElementById('addr').value;const r=await fetch('/api/account/'+encodeURIComponent(a));const s=await r.json();document.getElementById('balance').textContent=r.ok?'Balance: '+s.balance+' PNPT • nonce '+s.nonce:JSON.stringify(s)}catch(e){document.getElementById('balance').textContent=e.message}}
refresh();setInterval(refresh,5000)</script></body></html>`
