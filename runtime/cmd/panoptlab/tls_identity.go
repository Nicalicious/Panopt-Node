package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// createRPCTLSIdentity creates a node-specific self-signed server leaf. The
// operator must verify its fingerprint out of band or use a trusted certificate.
func createRPCTLSIdentity(certPath, keyPath, name string) (string, error) {
	if certPath == keyPath {
		return "", errors.New("certificate and key paths must differ")
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, " /\\\t\r\n") || strings.HasPrefix(name, "*.") {
		return "", errors.New("supply one IP address or DNS name")
	}
	ip := net.ParseIP(name)
	if ip != nil && (ip.IsUnspecified() || ip.IsMulticast()) {
		return "", errors.New("supply an address clients can actually use")
	}
	if ip == nil && (strings.Contains(name, ":") || strings.Contains(name, "..") || !strings.Contains(name, ".")) {
		return "", errors.New("supply a valid IP address or DNS name")
	}
	for _, path := range []string{certPath, keyPath} {
		if _, err := os.Lstat(path); err == nil {
			return "", fmt.Errorf("refusing to replace existing TLS file: %s", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	if err := os.MkdirAll(filepath.Dir(certPath), 0700); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
		return "", err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "Panopt Miner"},
		NotBefore: now.Add(-5 * time.Minute), NotAfter: now.Add(365 * 24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true, IsCA: false,
	}
	if ip != nil {
		template.IPAddresses = []net.IP{ip}
	} else {
		template.DNSNames = []string{name}
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return "", err
	}
	privateDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return "", err
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: privateDER})
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	privateFile, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	defer privateFile.Close()
	if _, err = privateFile.Write(privatePEM); err != nil {
		_ = os.Remove(keyPath)
		return "", err
	}
	if err = privateFile.Sync(); err != nil {
		_ = os.Remove(keyPath)
		return "", err
	}
	publicFile, err := os.OpenFile(certPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		_ = os.Remove(keyPath)
		return "", err
	}
	defer publicFile.Close()
	if _, err = publicFile.Write(publicPEM); err != nil {
		_ = os.Remove(certPath)
		_ = os.Remove(keyPath)
		return "", err
	}
	if err = publicFile.Sync(); err != nil {
		_ = os.Remove(certPath)
		_ = os.Remove(keyPath)
		return "", err
	}
	sum := sha256.Sum256(der)
	return strings.ToUpper(hex.EncodeToString(sum[:])), nil
}
