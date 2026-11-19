package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"panopt.local/coin/internal/core"
	"panopt.local/coin/internal/node"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	profile := flag.String("network", "testnet", "isolated local (fast) or testnet (2-minute minimum block interval)")
	genesis := flag.String("genesis", "", "REQUIRED: path to genesis.json containing the public founder allocation and pinned genesis hash")
	listen := flag.String("listen", "127.0.0.1:18777", "HTTP bind address (no authentication or TLS; do not expose publicly)")
	home, _ := os.UserHomeDir()
	data := flag.String("data", filepath.Join(home, ".panopt", "node"), "node data directory")
	peers := flag.String("peers", "", "optional comma-delimited HTTP peer URLs")
	flag.Parse()
	p, e := core.LoadGenesisProfile(*genesis, *profile)
	if e != nil {
		log.Fatal(e)
	}
	var addresses []string
	if *peers != "" {
		addresses = strings.Split(*peers, ",")
	}
	n, e := node.New(p, *data, addresses)
	if e != nil {
		log.Fatal(e)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go n.RunPeerSync(ctx)
	srv := &http.Server{Addr: *listen, Handler: n.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go func() {
		log.Printf("Panopt %s node at http://%s | block explorer: / | DEVELOPMENT SOFTWARE", p.ID, *listen)
		if e := srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
			log.Fatal(e)
		}
	}()
	<-ctx.Done()
	n.StopMining()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}
