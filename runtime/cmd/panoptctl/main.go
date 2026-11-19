package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"panopt.local/coin/internal/core"
	"panopt.local/coin/internal/walletfile"
	"path/filepath"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

func usage() {
	fmt.Fprintln(os.Stderr, `PANOPT CONTROL (experimental testnet)
  panoptctl wallet-new    -out wallet.json
  panoptctl genesis-create -wallet founder.json -network testnet -out genesis.json
  panoptctl genesis-verify -wallet founder.json -network testnet -file genesis.json
  panoptctl address       -wallet wallet.json
  panoptctl balance       -wallet wallet.json -node http://127.0.0.1:18777
  panoptctl send          -wallet wallet.json -to pnpt1... -amount 1.5 [-fee 0.00001000] [-node URL]
  panoptctl mine-start    -wallet wallet.json [-node URL]
  panoptctl mine-stop     [-node URL]
  panoptctl status        [-node URL]
  panoptctl peer-add      -url http://127.0.0.1:18778 [-node URL]
Use -wallet-password-stdin to create/unlock an encrypted development wallet.
Never publish a wallet backup or password; legacy JSON contains an unencrypted seed.`)
}
func readWallet(path, password string) (core.Wallet, error) {
	return walletfile.Read(path, password)
}
func req(method, node, path string, body any) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		b, e := json.Marshal(body)
		if e != nil {
			return nil, e
		}
		rd = bytes.NewReader(b)
	}
	r, e := http.NewRequest(method, node+path, rd)
	if e != nil {
		return nil, e
	}
	r.Header.Set("Content-Type", "application/json")
	if tokenPath := os.Getenv("PANOPT_RPC_TOKEN_FILE"); tokenPath != "" {
		token, err := os.ReadFile(tokenPath)
		if err != nil {
			return nil, err
		}
		r.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
	}
	resp, e := client.Do(r)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if e != nil {
		return nil, e
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, b)
	}
	return b, nil
}
func run() error {
	if len(os.Args) < 2 {
		usage()
		return errors.New("missing command")
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	node := fs.String("node", "http://127.0.0.1:18777", "node API URL")
	wallet := fs.String("wallet", "wallet.json", "wallet JSON file")
	out := fs.String("out", "wallet.json", "new wallet destination")
	to := fs.String("to", "", "recipient address")
	amount := fs.String("amount", "", "amount in PNPT")
	fee := fs.String("fee", "0.00001000", "fee in PNPT")
	peerURL := fs.String("url", "", "peer URL")
	network := fs.String("network", "testnet", "local or testnet")
	manifestFile := fs.String("file", "", "existing genesis manifest")
	passwordInput := fs.Bool("wallet-password-stdin", false, "read wallet password from stdin, never from command arguments")
	if e := fs.Parse(os.Args[2:]); e != nil {
		return e
	}
	password := ""
	if *passwordInput {
		raw, err := io.ReadAll(io.LimitReader(os.Stdin, 1026))
		if err != nil {
			return err
		}
		password = strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
		clear(raw)
		if password == "" || len(password) > 1024 {
			return errors.New("invalid wallet password input")
		}
	}
	switch cmd {
	case "wallet-new":
		w, e := core.NewWallet()
		if e != nil {
			return e
		}
		if e = walletfile.WriteNew(*out, w, password); e != nil {
			return e
		}
		if password == "" {
			fmt.Println("Legacy plaintext test wallet; do not use for valuable funds.")
		}
		fmt.Printf("Wallet saved to %s\nAddress: %s\n", *out, w.Address)
		return nil
	case "genesis-create":
		w, e := readWallet(*wallet, password)
		if e != nil {
			return e
		}
		manifest, e := core.NewGenesisManifest(*network, w.Address)
		if e != nil {
			return e
		}
		if e = os.MkdirAll(filepath.Dir(*out), 0755); e != nil {
			return e
		}
		f, e := os.OpenFile(*out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if e != nil {
			return e
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		e = enc.Encode(manifest)
		ce := f.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		fmt.Printf("Genesis manifest: %s\nFounder: %s\nAllocation: %s PNPT\nGenesis hash: %s\n", *out, w.Address, core.FormatCoins(core.FounderAllocation), manifest.GenesisHash)
		return nil
	case "genesis-verify":
		if strings.TrimSpace(*manifestFile) == "" {
			return errors.New("-file PATH is required")
		}
		w, e := readWallet(*wallet, password)
		if e != nil {
			return e
		}
		p, e := core.LoadGenesisProfile(*manifestFile, *network)
		if e != nil {
			return e
		}
		if p.FounderAddress != w.Address {
			return errors.New("founder wallet does not match genesis allocation; refusing to continue")
		}
		fmt.Printf("VERIFIED genesis=%s founder=%s allocation=%s PNPT\n", core.Genesis(p).Hash, w.Address, core.FormatCoins(core.FounderAllocation))
		return nil
	case "address":
		w, e := readWallet(*wallet, password)
		if e != nil {
			return e
		}
		fmt.Println(w.Address)
		return nil
	case "balance":
		w, e := readWallet(*wallet, password)
		if e != nil {
			return e
		}
		b, e := req("GET", *node, "/api/account/"+w.Address, nil)
		if e != nil {
			return e
		}
		fmt.Println(string(b))
		return nil
	case "status":
		b, e := req("GET", *node, "/api/status", nil)
		if e != nil {
			return e
		}
		var v any
		if e = json.Unmarshal(b, &v); e != nil {
			return e
		}
		out, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(out))
		return nil
	case "mine-start":
		w, e := readWallet(*wallet, password)
		if e != nil {
			return e
		}
		b, e := req("POST", *node, "/api/mining/start", map[string]string{"address": w.Address})
		if e != nil {
			return e
		}
		fmt.Println(string(b))
		return nil
	case "mine-stop":
		b, e := req("POST", *node, "/api/mining/stop", map[string]any{})
		if e != nil {
			return e
		}
		fmt.Println(string(b))
		return nil
	case "peer-add":
		if *peerURL == "" {
			return errors.New("provide -url for the peer")
		}
		b, e := req("POST", *node, "/api/peers", map[string]string{"url": *peerURL})
		if e != nil {
			return e
		}
		fmt.Println(string(b))
		return nil
	case "send":
		w, e := readWallet(*wallet, password)
		if e != nil {
			return e
		}
		if !core.ValidAddress(*to) {
			return errors.New("invalid -to recipient address")
		}
		amt, e := core.ParseCoins(*amount)
		if e != nil {
			return e
		}
		feeAtoms, e := core.ParseCoins(*fee)
		if e != nil {
			return e
		}
		status, e := req("GET", *node, "/api/status", nil)
		if e != nil {
			return e
		}
		var st struct {
			Network string `json:"network"`
		}
		if e = json.Unmarshal(status, &st); e != nil {
			return e
		}
		account, e := req("GET", *node, "/api/account/"+w.Address, nil)
		if e != nil {
			return e
		}
		var a struct {
			Nonce uint64 `json:"nonce"`
		}
		if e = json.Unmarshal(account, &a); e != nil {
			return e
		}
		t := core.Transaction{Network: st.Network, To: *to, Amount: amt, Fee: feeAtoms, Nonce: a.Nonce + 1}
		if e = core.Sign(&t, w); e != nil {
			return e
		}
		b, e := req("POST", *node, "/api/tx", t)
		if e != nil {
			return e
		}
		fmt.Printf("Submitted transaction at %s\n%s", time.Now().Format(time.RFC3339), b)
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %s", cmd)
	}
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "Error:", e)
		os.Exit(1)
	}
}
