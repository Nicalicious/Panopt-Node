package walletfile

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"panopt.local/coin/internal/core"
)

func TestEncryptedWalletRoundTripAndTampering(t *testing.T) {
	wallet, err := core.NewWallet()
	if err != nil {
		t.Fatal(err)
	}
	password := "disposable-test-password"
	first, err := Encode(wallet, password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Encode(wallet, password)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) || bytes.Contains(first, []byte(wallet.PrivateSeed)) ||
		bytes.Contains(first, []byte("private_seed_base64")) {
		t.Fatal("encryption randomness or secret boundary failed")
	}
	recovered, err := Decode(first, password)
	if err != nil || recovered != wallet {
		t.Fatalf("round trip failed: %v", err)
	}
	for _, wrong := range []string{"", "incorrect-test-password"} {
		if _, err := Decode(first, wrong); err == nil {
			t.Fatal("wrong password accepted")
		}
	}
	var e envelope
	if err := json.Unmarshal(first, &e); err != nil {
		t.Fatal(err)
	}
	e.Ciphertext[0] ^= 1
	damaged, _ := json.Marshal(e)
	if _, err := Decode(damaged, password); err == nil {
		t.Fatal("damaged ciphertext accepted")
	}
	if err := json.Unmarshal(first, &e); err != nil {
		t.Fatal(err)
	}
	e.Iterations++
	damaged, _ = json.Marshal(e)
	if _, err := Decode(damaged, password); err == nil {
		t.Fatal("unbounded work factor accepted")
	}
	if err := json.Unmarshal(first, &e); err != nil {
		t.Fatal(err)
	}
	other, _ := core.NewWallet()
	e.Address = other.Address
	damaged, _ = json.Marshal(e)
	if _, err := Decode(damaged, password); err == nil {
		t.Fatal("modified public address accepted")
	}
}

func TestLegacyCompatibilityAndNoOverwrite(t *testing.T) {
	wallet, _ := core.NewWallet()
	plain, _ := json.Marshal(wallet)
	if recovered, err := Decode(plain, ""); err != nil || recovered != wallet {
		t.Fatal("legacy read failed")
	}
	file := filepath.Join(t.TempDir(), "wallet.pnpt")
	if err := WriteNew(file, wallet, "test-wallet-password"); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(file)
	if err := WriteNew(file, wallet, "different-password"); err == nil {
		t.Fatal("existing wallet overwritten")
	}
	after, _ := os.ReadFile(file)
	if !bytes.Equal(before, after) {
		t.Fatal("wallet changed after rejected overwrite")
	}
	if _, err := Read(file, "test-wallet-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := Encode(wallet, "short"); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := Decode(make([]byte, maxSize+1), ""); err == nil {
		t.Fatal("oversized wallet accepted")
	}
}
