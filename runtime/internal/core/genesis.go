package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// GenesisManifest publishes the founder's address, allocation, and exact genesis hash.
// It contains NO private keys. Every participating node must explicitly pin this file.
type GenesisManifest struct {
	Format                 string `json:"format"`
	Network                string `json:"network"`
	FounderAddress         string `json:"founder_address"`
	FounderAllocationAtoms uint64 `json:"founder_allocation_atoms"`
	GenesisHash            string `json:"genesis_hash"`
}

func NewGenesisManifest(network, founder string) (GenesisManifest, error) {
	if !ValidAddress(founder) {
		return GenesisManifest{}, errors.New("invalid founder address")
	}
	p, err := ProfileFor(network)
	if err != nil {
		return GenesisManifest{}, err
	}
	p.FounderAddress = founder
	return GenesisManifest{Format: "panopt-founder-genesis-v4", Network: network,
		FounderAddress: founder, FounderAllocationAtoms: FounderAllocation,
		GenesisHash: Genesis(p).Hash}, nil
}

func LoadGenesisProfile(path, network string) (Profile, error) {
	if path == "" {
		return Profile{}, errors.New("-genesis PATH is required; founder genesis cannot be inferred or chosen automatically")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	var m GenesisManifest
	if err = json.Unmarshal(b, &m); err != nil {
		return Profile{}, fmt.Errorf("invalid genesis manifest: %w", err)
	}
	expected, err := NewGenesisManifest(network, m.FounderAddress)
	if err != nil {
		return Profile{}, err
	}
	if m != expected {
		return Profile{}, errors.New("genesis manifest invalid, changed, or for the wrong network")
	}
	p, err := ProfileFor(network)
	if err != nil {
		return Profile{}, err
	}
	p.FounderAddress = m.FounderAddress
	return p, nil
}
