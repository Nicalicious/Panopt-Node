// Package walletfile stores disposable Go-lab wallets, independently of consensus.
package walletfile

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"panopt.local/coin/internal/core"
)

const format = "panopt-development-wallet-v1"
const iterations = 600000
const maxSize = 64 * 1024

type envelope struct {
	Format     string `json:"format"`
	Address    string `json:"address"`
	Cipher     string `json:"cipher"`
	KDF        string `json:"kdf"`
	Iterations int    `json:"iterations"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

func aead(password string, salt []byte) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func Encode(wallet core.Wallet, password string) ([]byte, error) {
	if _, err := wallet.Private(); err != nil {
		return nil, err
	}
	plain, err := json.Marshal(wallet)
	if err != nil {
		return nil, err
	}
	defer clear(plain)
	if password == "" { // Compatibility for explicit legacy CLI callers only.
		return json.MarshalIndent(wallet, "", "  ")
	}
	if utf8.RuneCountInString(password) < 12 || len(password) > 1024 || strings.ContainsAny(password, "\r\n") {
		return nil, errors.New("wallet password must contain 12 or more characters, no newlines, at most 1024 bytes")
	}
	e := envelope{Format: format, Address: wallet.Address, Cipher: "AES-256-GCM",
		KDF: "PBKDF2-HMAC-SHA256", Iterations: iterations, Salt: make([]byte, 16), Nonce: make([]byte, 12)}
	if _, err := rand.Read(e.Salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(e.Nonce); err != nil {
		return nil, err
	}
	box, err := aead(password, e.Salt)
	if err != nil {
		return nil, err
	}
	e.Ciphertext = box.Seal(nil, e.Nonce, plain, []byte(format+":"+e.Address))
	return json.MarshalIndent(e, "", "  ")
}

func Decode(data []byte, password string) (core.Wallet, error) {
	var wallet core.Wallet
	if len(data) > maxSize {
		return wallet, errors.New("wallet file is too large")
	}
	var header struct {
		Format string `json:"format"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return wallet, err
	}
	if header.Format != "" {
		var e envelope
		if err := json.Unmarshal(data, &e); err != nil {
			return wallet, err
		}
		if e.Format != format || e.Cipher != "AES-256-GCM" || e.KDF != "PBKDF2-HMAC-SHA256" ||
			e.Iterations != iterations || len(e.Salt) != 16 || len(e.Nonce) != 12 ||
			!core.ValidAddress(e.Address) || len(e.Ciphertext) < 16 {
			return wallet, errors.New("unsupported or damaged encrypted wallet")
		}
		if password == "" {
			return wallet, errors.New("wallet password required; use -wallet-password-stdin")
		}
		if len(password) > 1024 {
			return wallet, errors.New("wallet password too long")
		}
		box, err := aead(password, e.Salt)
		if err != nil {
			return wallet, err
		}
		plain, err := box.Open(nil, e.Nonce, e.Ciphertext, []byte(format+":"+e.Address))
		if err != nil {
			return wallet, errors.New("incorrect wallet password or damaged wallet")
		}
		defer clear(plain)
		if err := json.Unmarshal(plain, &wallet); err != nil {
			return wallet, err
		}
		if wallet.Address != e.Address {
			return core.Wallet{}, errors.New("wallet address mismatch")
		}
	} else if err := json.Unmarshal(data, &wallet); err != nil {
		return wallet, err
	}
	_, err := wallet.Private()
	return wallet, err
}

func Read(path, password string) (core.Wallet, error) {
	file, err := os.Open(path)
	if err != nil {
		return core.Wallet{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return core.Wallet{}, err
	}
	defer clear(data)
	return Decode(data, password)
}

func WriteNew(path string, wallet core.Wallet, password string) error {
	data, err := Encode(wallet, password)
	if err != nil {
		return err
	}
	defer clear(data)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(append(data, '\n'))
	closeErr := file.Close()
	if err != nil {
		_ = os.Remove(path)
		return err
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return closeErr
	}
	return nil
}
