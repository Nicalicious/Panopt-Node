package node

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"panopt.local/coin/internal/core"
)

func TestPublicAPIRateLimit(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := n.PublicHandler()
	request := func(path, remote, forwarded string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.RemoteAddr = remote
		r.Header.Set("X-Forwarded-For", forwarded)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	for i := 0; i < int(publicRateBurst); i++ {
		if got := request("/api/status", "192.0.2.1:1234", "198.51.100.1"); got.Code != 200 {
			t.Fatalf("ordinary polling request %d returned %d", i, got.Code)
		}
	}
	if got := request("/api/status", "192.0.2.1:1234", "198.51.100.2"); got.Code != 429 || got.Header().Get("Retry-After") == "" {
		t.Fatalf("spoofed forwarded address bypassed limit: %d", got.Code)
	}
	if got := request("/api/status", "192.0.2.2:1234", "198.51.100.1"); got.Code != 200 {
		t.Fatalf("independent client blocked: %d", got.Code)
	}
	if got := request("/", "192.0.2.1:1234", ""); got.Code != 200 {
		t.Fatalf("static page was rate limited: %d", got.Code)
	}
}

func TestPublicAPIRateLimitTrustedProxy(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := n.SetTrustedProxies("192.0.2.10/32"); err != nil {
		t.Fatal(err)
	}
	handler := n.PublicHandler()
	request := func(remote, forwarded string) int {
		r := httptest.NewRequest(http.MethodGet, "/api/status", nil)
		r.RemoteAddr = remote
		r.Header.Set("X-Forwarded-For", forwarded)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	for i := 0; i < int(publicRateBurst); i++ {
		if got := request("192.0.2.10:1234", "198.51.100.1"); got != http.StatusOK {
			t.Fatalf("trusted client request %d returned %d", i, got)
		}
	}
	if got := request("192.0.2.10:1234", "203.0.113.9, 198.51.100.1"); got != http.StatusTooManyRequests {
		t.Fatalf("caller-supplied first hop bypassed limit: %d", got)
	}
	if got := request("192.0.2.10:1234", "198.51.100.2"); got != http.StatusOK {
		t.Fatalf("second client behind proxy was blocked: %d", got)
	}
	if got := request("192.0.2.11:1234", "198.51.100.2"); got != http.StatusOK {
		t.Fatalf("untrusted peer was blocked: %d", got)
	}
}

func TestPublicRateLimitRefillAndBoundedPeers(t *testing.T) {
	l := &publicRateLimiter{}
	now := time.Unix(1000, 0)
	for i := 0; i < int(publicRateBurst); i++ {
		if allowed, _ := l.allow("[2001:db8::1]:1234", 1, now); !allowed {
			t.Fatal("burst blocked early")
		}
	}
	if allowed, _ := l.allow("[2001:db8::1]:1234", 1, now); allowed {
		t.Fatal("burst exceeded")
	}
	if allowed, _ := l.allow("[2001:db8::1]:1234", 1, now.Add(time.Second)); !allowed {
		t.Fatal("token did not refill")
	}
	if allowed, _ := l.allow("bad-remote", 1, now); allowed {
		t.Fatal("unparseable peer bypassed limit")
	}
	for i := 0; i < publicRateMaxPeers; i++ {
		peer := publicRateClient{tokens: 1, seen: now}
		l.clients["test-peer-"+string(rune(i+1))] = peer
	}
	if allowed, _ := l.allow("192.0.2.8:1234", 1, now); allowed {
		t.Fatal("peer map exceeded capacity")
	}
	if allowed, _ := l.allow("192.0.2.8:1234", 1, now.Add(3*time.Minute)); !allowed {
		t.Fatal("stale peers were not removed")
	}
}
