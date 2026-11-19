// panoptlab runs the legacy protocol behind separated development listeners.
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"panopt.local/coin/internal/core"
	"panopt.local/coin/internal/node"
	"strings"
	"syscall"
	"time"
)

func main() {
	network := flag.String("network", "testnet", "legacy local or testnet network")
	genesis := flag.String("genesis", "", "public genesis manifest")
	data := flag.String("data", "/data", "chain directory")
	rpc := flag.String("rpc-listen", "127.0.0.1:28777", "authenticated management listener")
	rpcCert := flag.String("rpc-tls-cert", "", "TLS certificate for LAN management")
	rpcKey := flag.String("rpc-tls-key", "", "TLS private key for LAN management")
	initRPCTLS := flag.String("init-rpc-tls-for", "", "create a unique local HTTPS certificate for one IP address or DNS name and exit")
	peer := flag.String("p2p-listen", "127.0.0.1:28778", "experimental peer listener")
	web := flag.String("web-listen", "127.0.0.1:28779", "read-only legacy explorer")
	tokenFile := flag.String("rpc-token-file", "", "file containing at least 32 bytes of random token")
	peers := flag.String("peers", "", "comma-separated peer URLs")
	trustedProxies := flag.String("trusted-proxies", "", "comma-separated CIDRs allowed to supply X-Forwarded-For for public API rate limits")
	mine := flag.String("mine-address", "", "optional public test mining address")
	check := flag.String("healthcheck", "", "check a read-only status URL then exit")
	flag.Parse()
	if *initRPCTLS != "" {
		if *rpcCert == "" || *rpcKey == "" {
			log.Fatal("certificate and key output paths are required")
		}
		fingerprint, err := createRPCTLSIdentity(*rpcCert, *rpcKey, *initRPCTLS)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Local miner HTTPS certificate created. SHA-256 fingerprint:", fingerprint)
		return
	}
	if *check != "" {
		client := &http.Client{Timeout: 3 * time.Second}
		response, err := client.Get(*check)
		if err != nil {
			log.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			log.Fatal("unhealthy status")
		}
		return
	}
	secret, err := os.ReadFile(*tokenFile)
	if err != nil {
		log.Fatal("cannot read RPC token file: ", err)
	}
	token := strings.TrimSpace(string(secret))
	if len(token) < 32 {
		log.Fatal("RPC token must contain at least 32 bytes")
	}
	host, _, err := net.SplitHostPort(*rpc)
	if err != nil {
		log.Fatal("invalid RPC listen address: ", err)
	}
	ip := net.ParseIP(host)
	if (ip == nil || !ip.IsLoopback()) && (*rpcCert == "" || *rpcKey == "") {
		log.Fatal("non-loopback management requires a TLS certificate and key")
	}
	p, err := core.LoadGenesisProfile(*genesis, *network)
	if err != nil {
		log.Fatal(err)
	}
	var peerURLs []string
	if *peers != "" {
		peerURLs = strings.Split(*peers, ",")
	}
	n, err := node.New(p, *data, peerURLs)
	if err != nil {
		log.Fatal(err)
	}
	if err := n.SetTrustedProxies(*trustedProxies); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go n.RunPeerSync(ctx)
	if err := n.StartConfiguredMining(*mine); err != nil {
		log.Fatal(err)
	}
	errors := make(chan error, 3)
	var servers []*http.Server
	for _, endpoint := range []struct {
		address string
		handler http.Handler
		tls     bool
	}{
		{*rpc, n.RPCHandler(token), *rpcCert != ""}, {*peer, n.PeerHandler(), false}, {*web, n.PublicHandler(), false},
	} {
		server := &http.Server{Addr: endpoint.address, Handler: endpoint.handler,
			ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
			WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192,
			TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13}}
		servers = append(servers, server)
		go func() {
			var err error
			if endpoint.tls {
				err = server.ListenAndServeTLS(*rpcCert, *rpcKey)
			} else {
				err = server.ListenAndServe()
			}
			if err != nil && err != http.ErrServerClosed {
				errors <- err
			}
		}()
	}
	log.Print("Panopt legacy development lab; transparent transactions, experimental consensus")
	var failure error
	select {
	case <-ctx.Done():
	case failure = <-errors:
		stop()
	}
	n.StopMining()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, server := range servers {
		_ = server.Shutdown(shutdown)
	}
	if failure != nil {
		fmt.Fprintln(os.Stderr, failure)
		os.Exit(1)
	}
}
