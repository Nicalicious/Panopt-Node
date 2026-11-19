package main

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCreateRPCTLSIdentity(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	fingerprint, err := createRPCTLSIdentity(certPath, keyPath, "192.0.2.7")
	if err != nil {
		t.Fatal(err)
	}
	pair, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if cert.IsCA || cert.VerifyHostname("192.0.2.7") != nil || cert.VerifyHostname("192.0.2.8") == nil {
		t.Fatal("generated certificate has wrong CA or IP identity")
	}
	derHash := sha256.Sum256(pair.Certificate[0])
	if fingerprint != strings.ToUpper(hex.EncodeToString(derHash[:])) || cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature) != nil {
		t.Fatal("certificate fingerprint or self-signature is wrong")
	}
	if len(cert.DNSNames) != 0 || len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Fatal("generated certificate includes an unexpected name or purpose")
	}
	if _, err := createRPCTLSIdentity(certPath, keyPath, "192.0.2.7"); err == nil {
		t.Fatal("existing certificate was overwritten")
	}
	for _, name := range []string{"", "0.0.0.0", "0.0.0.0 extra", "*.example.test", "invalid..example.test"} {
		if _, err := createRPCTLSIdentity(filepath.Join(dir, name+".pem"), filepath.Join(dir, name+".key"), name); err == nil {
			t.Fatalf("accepted invalid name %q", name)
		}
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(keyPath); err != nil || info.Mode().Perm()&0077 != 0 {
			t.Fatal("private key is readable by group or others")
		}
	}
}

func TestCreateRPCTLSIdentityDNS(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if _, err := createRPCTLSIdentity(certPath, keyPath, "miner.example.test"); err != nil {
		t.Fatal(err)
	}
	pair, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if cert.VerifyHostname("miner.example.test") != nil || cert.VerifyHostname("other.example.test") == nil || len(cert.IPAddresses) != 0 {
		t.Fatal("DNS identity is wrong")
	}
}
