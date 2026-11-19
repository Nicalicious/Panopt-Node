// Package core implements an experimental, independently validating Proof-of-Work ledger.
// It is intended for isolated development and test networks, NOT for valuable mainnet funds.
package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const (
	AtomsPerCoin        uint64 = 100_000_000
	InitialCeiling      uint64 = 25_000_000 * AtomsPerCoin
	FounderAllocation   uint64 = 1_000_000 * AtomsPerCoin
	FirstAnnualEmission uint64 = 25_000 * AtomsPerCoin
	BlocksPerYear       uint64 = 365 * 24 * 30 // 2-minute blocks
	EmissionYears       uint64 = (InitialCeiling - FounderAllocation) / FirstAnnualEmission
	MaxTxPerBlock              = 200
	MinTxFee            uint64 = 1000 // 0.00001000 PNPT
)

type Profile struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	GenesisTime        int64  `json:"genesis_time"`
	TargetBlockSeconds int64  `json:"target_block_seconds"`
	InitialDifficulty  uint8  `json:"initial_difficulty_bits"`
	FounderAddress     string `json:"founder_address"`
}

func ProfileFor(name string) (Profile, error) {
	switch name {
	case "local":
		return Profile{ID: "panopt-local-v4", Name: "local", GenesisTime: 1792262400, TargetBlockSeconds: 2, InitialDifficulty: 7}, nil
	case "testnet":
		return Profile{ID: "panopt-testnet-v4", Name: "testnet", GenesisTime: 1792262400, TargetBlockSeconds: 120, InitialDifficulty: 22}, nil
	default:
		return Profile{}, fmt.Errorf("unknown network %q: choose local or testnet", name)
	}
}

type Account struct {
	Balance uint64 `json:"balance_atoms"`
	Nonce   uint64 `json:"nonce"`
}
type Transaction struct {
	Network       string `json:"network"`
	FromPublicKey string `json:"from_public_key"`
	To            string `json:"to"`
	Amount        uint64 `json:"amount_atoms"`
	Fee           uint64 `json:"fee_atoms"`
	Nonce         uint64 `json:"nonce"`
	Signature     string `json:"signature"`
}
type GenesisAllocation struct {
	Address string `json:"address"`
	Amount  uint64 `json:"amount_atoms"`
}
type Block struct {
	Height             uint64              `json:"height"`
	Network            string              `json:"network,omitempty"`
	GenesisAllocations []GenesisAllocation `json:"genesis_allocations,omitempty"`
	PrevHash           string              `json:"prev_hash"`
	Timestamp          int64               `json:"timestamp"`
	Difficulty         uint8               `json:"difficulty_bits"`
	Nonce              uint64              `json:"nonce"`
	Miner              string              `json:"miner"`
	Transactions       []Transaction       `json:"transactions"`
	Hash               string              `json:"hash"`
}
type Wallet struct {
	Address     string `json:"address"`
	PrivateSeed string `json:"private_seed_base64"`
	PublicKey   string `json:"public_key_hex"`
}
type State struct {
	Accounts map[string]Account `json:"accounts"`
	Issued   uint64             `json:"issued_atoms"`
	Burned   uint64             `json:"burned_atoms"`
}

func Hash(v any) string {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func BlockHash(b Block) string  { b.Hash = ""; return Hash(b) }
func TxID(t Transaction) string { return Hash(t) }
func Address(pub ed25519.PublicKey) string {
	s := sha256.Sum256(pub)
	return "pnpt1" + hex.EncodeToString(s[:20])
}
func ValidAddress(a string) bool {
	if len(a) != 45 || !strings.HasPrefix(a, "pnpt1") {
		return false
	}
	_, e := hex.DecodeString(a[5:])
	return e == nil
}

func NewWallet() (Wallet, error) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return Wallet{}, e
	}
	return Wallet{Address(pub), base64.StdEncoding.EncodeToString(priv.Seed()), hex.EncodeToString(pub)}, nil
}
func (w Wallet) Private() (ed25519.PrivateKey, error) {
	seed, e := base64.StdEncoding.DecodeString(w.PrivateSeed)
	if e != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("wallet seed is invalid")
	}
	priv := ed25519.NewKeyFromSeed(seed)
	if Address(priv.Public().(ed25519.PublicKey)) != w.Address {
		return nil, errors.New("wallet seed/address mismatch")
	}
	return priv, nil
}
func SignaturePayload(t Transaction) []byte { t.Signature = ""; b, _ := json.Marshal(t); return b }
func Sign(t *Transaction, w Wallet) error {
	priv, e := w.Private()
	if e != nil {
		return e
	}
	t.FromPublicKey = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	t.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, SignaturePayload(*t)))
	return nil
}
func VerifySignature(t Transaction) (string, error) {
	if len(t.FromPublicKey) != 64 || len(t.Signature) > 100 {
		return "", errors.New("invalid signature fields")
	}
	pub, e := hex.DecodeString(t.FromPublicKey)
	if e != nil || len(pub) != ed25519.PublicKeySize {
		return "", errors.New("invalid public key")
	}
	sig, e := base64.StdEncoding.DecodeString(t.Signature)
	if e != nil || len(sig) != ed25519.SignatureSize {
		return "", errors.New("invalid signature encoding")
	}
	if !ed25519.Verify(pub, SignaturePayload(t), sig) {
		return "", errors.New("bad signature")
	}
	return Address(pub), nil
}

// RewardAt distributes 25,000 PNPT across each 262,800-block height-year.
// Genesis accounts for 1m; the remaining 24m is exhausted after 960 years.
// No burn restores issuance capacity. This is the v4 testnet policy, not mainnet.
func RewardAt(height uint64) uint64 {
	if height == 0 || height > EmissionYears*BlocksPerYear {
		return 0
	}
	base := FirstAnnualEmission / BlocksPerYear
	rem := FirstAnnualEmission % BlocksPerYear
	pos := (height-1)%BlocksPerYear + 1
	return base + (pos*rem)/BlocksPerYear - ((pos-1)*rem)/BlocksPerYear
}

// CeilingAt is a fixed lifetime issuance limit on the v4 testnet.
func CeilingAt(_ uint64) uint64 { return InitialCeiling }
func Genesis(p Profile) Block {
	b := Block{Height: 0, Network: p.ID, GenesisAllocations: []GenesisAllocation{{Address: p.FounderAddress, Amount: FounderAllocation}}, PrevHash: "", Timestamp: p.GenesisTime, Difficulty: 0, Nonce: 0, Miner: "", Transactions: []Transaction{}}
	b.Hash = BlockHash(b)
	return b
}
func EmptyState() State { return State{Accounts: make(map[string]Account)} }
func GenesisState(p Profile) State {
	s := EmptyState()
	s.Accounts[p.FounderAddress] = Account{Balance: FounderAllocation}
	s.Issued = FounderAllocation
	return s
}
func CloneState(s State) State {
	c := State{Accounts: make(map[string]Account, len(s.Accounts)), Issued: s.Issued, Burned: s.Burned}
	for a, v := range s.Accounts {
		c.Accounts[a] = v
	}
	return c
}
func ApplyTx(s *State, t Transaction, p Profile) (uint64, error) {
	if t.Network != p.ID {
		return 0, errors.New("wrong chain ID")
	}
	if !ValidAddress(t.To) {
		return 0, errors.New("invalid recipient address")
	}
	if t.Amount == 0 || t.Fee < MinTxFee {
		return 0, errors.New("amount must be positive and fee must meet minimum")
	}
	if t.Amount > InitialCeiling || t.Fee > InitialCeiling || t.Amount > math.MaxUint64-t.Fee {
		return 0, errors.New("transaction amount overflow")
	}
	from, e := VerifySignature(t)
	if e != nil {
		return 0, e
	}
	a := s.Accounts[from]
	if t.Nonce != a.Nonce+1 {
		return 0, fmt.Errorf("nonce mismatch: expected %d", a.Nonce+1)
	}
	cost := t.Amount + t.Fee
	if a.Balance < cost {
		return 0, errors.New("insufficient balance")
	}
	a.Balance -= cost
	a.Nonce++
	s.Accounts[from] = a
	r := s.Accounts[t.To]
	if r.Balance > math.MaxUint64-t.Amount {
		return 0, errors.New("recipient overflow")
	}
	r.Balance += t.Amount
	s.Accounts[t.To] = r
	return t.Fee, nil
}
func MeetsDifficulty(hexHash string, bits uint8) bool {
	raw, e := hex.DecodeString(hexHash)
	if e != nil || len(raw) != 32 {
		return false
	}
	for i := uint8(0); i < bits; i++ {
		if raw[i/8]&(0x80>>(i%8)) != 0 {
			return false
		}
	}
	return true
}
func ExpectedDifficulty(blocks []Block, p Profile) uint8 {
	// Ignore the genesis-to-first-block interval so deployment delay cannot
	// skew the initial retarget. Use 20 observed block intervals thereafter.
	if len(blocks) < 22 {
		return p.InitialDifficulty
	}
	prev := blocks[len(blocks)-1]
	start := blocks[len(blocks)-21]
	elapsed := prev.Timestamp - start.Timestamp
	target := 20 * p.TargetBlockSeconds
	if elapsed < target*2/3 && prev.Difficulty < 40 {
		return prev.Difficulty + 1
	}
	if elapsed > target*3/2 && prev.Difficulty > 4 {
		return prev.Difficulty - 1
	}
	return prev.Difficulty
}
func ValidateBlock(previous []Block, state State, block Block, p Profile, now int64) (State, error) {
	if len(previous) == 0 {
		return state, errors.New("no genesis")
	}
	prev := previous[len(previous)-1]
	if block.Height != prev.Height+1 || block.PrevHash != prev.Hash {
		return state, errors.New("height or parent hash mismatch")
	}
	if !ValidAddress(block.Miner) {
		return state, errors.New("invalid miner address")
	}
	if block.Timestamp <= prev.Timestamp {
		return state, errors.New("block timestamp must advance past parent")
	}
	if block.Timestamp > now+30 {
		return state, errors.New("block too far in the future")
	}
	if block.Difficulty != ExpectedDifficulty(previous, p) {
		return state, errors.New("unexpected PoW difficulty")
	}
	if len(block.Transactions) > MaxTxPerBlock {
		return state, errors.New("too many transactions")
	}
	serialized, _ := json.Marshal(block)
	if len(serialized) > 2_000_000 {
		return state, errors.New("block too large")
	}
	if block.Hash != BlockHash(block) || !MeetsDifficulty(block.Hash, block.Difficulty) {
		return state, errors.New("invalid block hash or proof of work")
	}
	s := CloneState(state)
	var fees uint64
	for _, t := range block.Transactions {
		f, e := ApplyTx(&s, t, p)
		if e != nil {
			return state, e
		}
		if fees > math.MaxUint64-f {
			return state, errors.New("fee overflow")
		}
		fees += f
	}
	reward := RewardAt(block.Height)
	if s.Issued > math.MaxUint64-reward {
		return state, errors.New("issuance overflow")
	}
	s.Issued += reward
	// 1% of transaction fees is burned; integer truncation is intentional.
	burned := fees / 100
	if s.Burned > math.MaxUint64-burned {
		return state, errors.New("burn counter overflow")
	}
	s.Burned += burned
	minerReward := reward + fees - burned
	m := s.Accounts[block.Miner]
	if m.Balance > math.MaxUint64-minerReward {
		return state, errors.New("miner balance overflow")
	}
	m.Balance += minerReward
	s.Accounts[block.Miner] = m
	if s.Issued < s.Burned || s.Issued > CeilingAt(block.Height) {
		return state, errors.New("monetary ceiling violated")
	}
	return s, nil
}
func VerifyChain(blocks []Block, p Profile, now int64) (State, error) {
	if !ValidAddress(p.FounderAddress) {
		return State{}, errors.New("missing or invalid founder address in local genesis configuration")
	}
	if len(blocks) == 0 || blocks[0].Hash != Genesis(p).Hash || BlockHash(blocks[0]) != Genesis(p).Hash {
		return State{}, errors.New("invalid genesis")
	}
	s := GenesisState(p)
	for i := 1; i < len(blocks); i++ {
		var e error
		s, e = ValidateBlock(blocks[:i], s, blocks[i], p, now)
		if e != nil {
			return State{}, fmt.Errorf("block %d: %w", i, e)
		}
	}
	return s, nil
}
func TotalWork(blocks []Block) *big.Int {
	w := big.NewInt(0)
	for i := 1; i < len(blocks); i++ {
		w.Add(w, new(big.Int).Lsh(big.NewInt(1), uint(blocks[i].Difficulty)))
	}
	return w
}
func ParseCoins(s string) (uint64, error) {
	if s == "" || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return 0, errors.New("invalid coin amount")
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, errors.New("invalid coin precision")
	}
	whole, e := strconv.ParseUint(parts[0], 10, 64)
	if e != nil || whole > math.MaxUint64/AtomsPerCoin {
		return 0, errors.New("amount too large or invalid")
	}
	value := whole * AtomsPerCoin
	if len(parts) == 2 {
		if len(parts[1]) == 0 || len(parts[1]) > 8 {
			return 0, errors.New("maximum 8 decimal places")
		}
		frac, e := strconv.ParseUint(parts[1]+strings.Repeat("0", 8-len(parts[1])), 10, 64)
		if e != nil || value > math.MaxUint64-frac {
			return 0, errors.New("invalid decimal amount")
		}
		value += frac
	}
	return value, nil
}
func FormatCoins(v uint64) string { return fmt.Sprintf("%d.%08d", v/AtomsPerCoin, v%AtomsPerCoin) }
func Now() int64                  { return time.Now().Unix() }
