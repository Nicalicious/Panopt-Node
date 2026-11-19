package core

import "testing"

// The replay test below characterizes a remaining legacy security defect.
// The retarget test verifies that v4 fixed the v3 difficulty deadlock.
func TestAuditLegacyCrossGenesisReplay(t *testing.T) {
	sender, _ := NewWallet()
	a, _ := NewWallet()
	b, _ := NewWallet()
	p, _ := ProfileFor("local")
	p.FounderAddress = a.Address
	q := p
	q.FounderAddress = b.Address
	if Genesis(p).Hash == Genesis(q).Hash {
		t.Fatal("test requires different genesis")
	}
	tx := Transaction{Network: p.ID, To: a.Address, Amount: 1, Fee: MinTxFee, Nonce: 1}
	if err := Sign(&tx, sender); err != nil {
		t.Fatal(err)
	}
	for _, profile := range []Profile{p, q} {
		state := GenesisState(profile)
		state.Accounts[sender.Address] = Account{Balance: MinTxFee + 1}
		if _, err := ApplyTx(&state, tx, profile); err != nil {
			t.Fatal("legacy replay reproduction changed", err)
		}
	}
}

func TestRetargetRespondsToFastAndSlowBlocks(t *testing.T) {
	for _, network := range []string{"local", "testnet"} {
		p, _ := ProfileFor(network)
		for _, tc := range []struct {
			name    string
			spacing int64
			want    uint8
		}{
			{"fast", p.TargetBlockSeconds / 2, p.InitialDifficulty + 1},
			{"target", p.TargetBlockSeconds, p.InitialDifficulty},
			{"slow", p.TargetBlockSeconds * 2, p.InitialDifficulty - 1},
		} {
			blocks := make([]Block, 22)
			for i := range blocks {
				blocks[i] = Block{Height: uint64(i), Timestamp: p.GenesisTime + int64(i)*tc.spacing, Difficulty: p.InitialDifficulty}
			}
			if got := ExpectedDifficulty(blocks, p); got != tc.want {
				t.Fatalf("%s %s: difficulty %d, want %d", network, tc.name, got, tc.want)
			}
		}
	}
}
