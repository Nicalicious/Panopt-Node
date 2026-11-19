package core

import (
	"strings"
	"testing"
)

var benchmarkHash string

func BenchmarkBlockHash(b *testing.B) {
	block := Block{Height: 1, PrevHash: strings.Repeat("0", 64), Timestamp: 1792261800, Difficulty: 22, Miner: "pnpt1d10d6090fca41f396c950cf52482b8f2207a8792", Transactions: []Transaction{}}
	for i := 0; i < b.N; i++ {
		block.Nonce = uint64(i)
		benchmarkHash = BlockHash(block)
	}
}

func TestMonetaryRules(t *testing.T) {
	if RewardAt(0) != 0 {
		t.Fatal("genesis minted coins")
	}
	var issued uint64
	for h := uint64(1); h <= BlocksPerYear; h++ {
		issued += RewardAt(h)
	}
	if issued != FirstAnnualEmission {
		t.Fatalf("first year issued %d, want %d", issued, FirstAnnualEmission)
	}
	if CeilingAt(0) != InitialCeiling {
		t.Fatal("genesis supply ceiling wrong")
	}
	if CeilingAt(BlocksPerYear) != InitialCeiling || CeilingAt(1000*BlocksPerYear) != InitialCeiling {
		t.Fatal("v4 lifetime ceiling must not grow")
	}
	if EmissionYears != 960 || FounderAllocation+EmissionYears*FirstAnnualEmission != InitialCeiling {
		t.Fatal("25,000 PNPT/year does not exhaust exactly 24m miner allocation")
	}
	if RewardAt(EmissionYears*BlocksPerYear) == 0 || RewardAt(EmissionYears*BlocksPerYear+1) != 0 {
		t.Fatal("subsidy must stop exactly at the lifetime cap")
	}
}
func TestCoinPrecision(t *testing.T) {
	for _, s := range []string{"0", "1", "1.23", "0.00000001", "25000000.00000000"} {
		a, e := ParseCoins(s)
		if e != nil {
			t.Fatal(s, e)
		}
		b, e := ParseCoins(FormatCoins(a))
		if e != nil || a != b {
			t.Fatal(s, a, b, e)
		}
	}
	for _, s := range []string{"-1", "1.000000001", "", "1.", "1.2.3", "1e5", "184467440738.0"} {
		if _, e := ParseCoins(s); e == nil {
			t.Errorf("should reject %q", s)
		}
	}
}
func proof(b *Block) {
	for i := uint64(0); ; i++ {
		b.Nonce = i
		b.Hash = BlockHash(*b)
		if MeetsDifficulty(b.Hash, b.Difficulty) {
			return
		}
	}
}
func TestTransfersPoWAndValidation(t *testing.T) {
	p, _ := ProfileFor("local")
	p.GenesisTime = Now() - 120
	w1, _ := NewWallet()
	w2, _ := NewWallet()
	p.FounderAddress = w2.Address
	if w1.Address == w2.Address {
		t.Fatal("duplicate wallet")
	}
	genesis := Genesis(p)
	blocks := []Block{genesis}
	state := GenesisState(p)
	b1 := Block{Height: 1, PrevHash: genesis.Hash, Timestamp: Now() - 10, Difficulty: ExpectedDifficulty(blocks, p), Miner: w1.Address, Transactions: []Transaction{}}
	proof(&b1)
	var e error
	state, e = ValidateBlock(blocks, state, b1, p, Now())
	if e != nil {
		t.Fatal("mining rejected", e)
	}
	blocks = append(blocks, b1)
	amount, _ := ParseCoins("0.05")
	fee, _ := ParseCoins("0.00001000")
	tx := Transaction{Network: p.ID, To: w2.Address, Amount: amount, Fee: fee, Nonce: 1}
	if e = Sign(&tx, w1); e != nil {
		t.Fatal(e)
	}
	b2 := Block{Height: 2, PrevHash: b1.Hash, Timestamp: Now(), Difficulty: ExpectedDifficulty(blocks, p), Miner: w1.Address, Transactions: []Transaction{tx}}
	proof(&b2)
	state2, e := ValidateBlock(blocks, state, b2, p, Now())
	if e != nil {
		t.Fatal("transfer rejected", e)
	}
	if state2.Accounts[w2.Address].Balance != FounderAllocation+amount {
		t.Fatal("recipient balance wrong")
	}
	if state2.Burned != fee/100 {
		t.Fatal("fee burn wrong")
	}
	if state2.Accounts[w1.Address].Nonce != 1 {
		t.Fatal("sender nonce wrong")
	}
	if state2.Accounts[w1.Address].Balance+state2.Accounts[w2.Address].Balance != state2.Issued-state2.Burned {
		t.Fatal("supply and balances do not reconcile")
	}
	blocks = append(blocks, b2)
	verified, e := VerifyChain(blocks, p, Now())
	if e != nil || verified.Issued != state2.Issued {
		t.Fatal("failed to replay valid chain", e)
	}
	bad := b2
	bad.Nonce++
	if _, e = ValidateBlock(blocks[:2], state, bad, p, Now()); e == nil {
		t.Fatal("accepted invalid PoW")
	}
	replay := Transaction{Network: p.ID, To: w2.Address, Amount: amount, Fee: fee, Nonce: 1}
	_ = Sign(&replay, w1)
	if _, e = ApplyTx(&state2, replay, p); e == nil {
		t.Fatal("accepted duplicate nonce")
	}
	altered := tx
	altered.Amount++
	if _, e = ApplyTx(&state, altered, p); e == nil || !strings.Contains(e.Error(), "signature") {
		t.Fatal("accepted signature tampering", e)
	}
}
func TestNoRepeatedTimestamp(t *testing.T) {
	p, _ := ProfileFor("local")
	p.GenesisTime = Now() - 120
	w, _ := NewWallet()
	p.FounderAddress = w.Address
	g := Genesis(p)
	blocks := []Block{g}
	b := Block{Height: 1, PrevHash: g.Hash, Timestamp: g.Timestamp, Difficulty: p.InitialDifficulty, Miner: w.Address, Transactions: []Transaction{}}
	proof(&b)
	if _, e := ValidateBlock(blocks, GenesisState(p), b, p, Now()); e == nil {
		t.Fatal("accepted block without advancing parent timestamp")
	}
	b.Timestamp = g.Timestamp + 1
	proof(&b)
	if _, e := ValidateBlock(blocks, GenesisState(p), b, p, Now()); e != nil {
		t.Fatal("rejected valid fast block", e)
	}
}

func TestFounderGenesisAndManifest(t *testing.T) {
	founder, err := NewWallet()
	if err != nil {
		t.Fatal(err)
	}
	other, _ := NewWallet()
	m, err := NewGenesisManifest("testnet", founder.Address)
	if err != nil {
		t.Fatal(err)
	}
	if m.FounderAllocationAtoms != 1_000_000*AtomsPerCoin {
		t.Fatal("wrong founder premine")
	}
	p, _ := ProfileFor("testnet")
	p.FounderAddress = founder.Address
	if Genesis(p).Hash != m.GenesisHash {
		t.Fatal("genesis hash not deterministic")
	}
	state, err := VerifyChain([]Block{Genesis(p)}, p, Now())
	if err != nil {
		t.Fatal(err)
	}
	if state.Issued != FounderAllocation || state.Burned != 0 || state.Accounts[founder.Address].Balance != FounderAllocation {
		t.Fatal("founder balance or supply accounting invalid")
	}
	changed := p
	changed.FounderAddress = other.Address
	if _, err := VerifyChain([]Block{Genesis(p)}, changed, Now()); err == nil {
		t.Fatal("accepted different founder's genesis")
	}
	if state.Issued > InitialCeiling {
		t.Fatal("premine exceeds the initial ceiling")
	}
}
