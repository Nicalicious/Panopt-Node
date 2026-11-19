// panoptgenesis creates a public testnet manifest from a public founder address.
// It never accepts or reads a wallet private key.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"panopt.local/coin/internal/core"
)

func main() {
	network := flag.String("network", "testnet", "network profile")
	founder := flag.String("founder", "", "public founder address")
	flag.Parse()
	manifest, err := core.NewGenesisManifest(*network, *founder)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(manifest); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
