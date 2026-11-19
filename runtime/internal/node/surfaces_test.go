package node

import (
	"net/http"
	"net/http/httptest"
	"panopt.local/coin/internal/core"
	"strings"
	"testing"
)

func TestMinerBrowserSession(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := n.RPCHandler("test-secret")
	login := httptest.NewRequest(http.MethodPost, "https://miner.example/admin/session", strings.NewReader(`{"remember":true}`))
	login.Header.Set("Origin", "https://miner.example")
	login.Header.Set("Authorization", "Bearer test-secret")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, login)
	if w.Code != http.StatusNoContent {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].MaxAge < 29*24*3600 || strings.Contains(cookies[0].Value, "test-secret") {
		t.Fatalf("unsafe session cookie: %+v", cookies)
	}
	call := func(method, path, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://miner.example"+path, strings.NewReader(`{}`))
		req.AddCookie(cookies[0])
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		return out
	}
	if got := call(http.MethodGet, "/api/status", ""); got.Code != 200 {
		t.Fatalf("cookie status: %d", got.Code)
	}
	if got := call(http.MethodGet, "/api/chain", ""); got.Code != 401 {
		t.Fatalf("cookie gained chain RPC: %d", got.Code)
	}
	if got := call(http.MethodPost, "/api/tx", "https://miner.example"); got.Code != 401 {
		t.Fatalf("cookie gained transaction RPC: %d", got.Code)
	}
	tampered := httptest.NewRequest(http.MethodGet, "https://miner.example/api/status", nil)
	tampered.AddCookie(&http.Cookie{Name: adminCookieName("miner.example"), Value: cookies[0].Value + "x"})
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, tampered)
	if w.Code != 401 {
		t.Fatalf("tampered cookie: %d", w.Code)
	}
	otherPort := httptest.NewRequest(http.MethodGet, "https://miner.example:18778/api/status", nil)
	otherPort.AddCookie(cookies[0])
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, otherPort)
	if w.Code != 401 {
		t.Fatalf("session crossed miner ports: %d", w.Code)
	}
	if got := call(http.MethodPost, "/api/mining/stop", ""); got.Code != 401 {
		t.Fatalf("missing origin: %d", got.Code)
	}
	if got := call(http.MethodPost, "/api/mining/stop", "https://attacker.example"); got.Code != 401 {
		t.Fatalf("cross-site origin: %d", got.Code)
	}
	if got := call(http.MethodPost, "/api/mining/stop", "https://miner.example"); got.Code != 200 {
		t.Fatalf("same-origin control: %d", got.Code)
	}
	logout := call(http.MethodDelete, "/admin/session", "https://miner.example")
	if logout.Code != 204 || len(logout.Result().Cookies()) != 1 || logout.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatalf("logout: %d", logout.Code)
	}
	bad := httptest.NewRequest(http.MethodPost, "https://miner.example/admin/session", strings.NewReader(`{"remember":false}`))
	bad.Header.Set("Origin", "https://miner.example")
	bad.Header.Set("Authorization", "Bearer wrong")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, bad)
	if w.Code != 401 {
		t.Fatalf("wrong token: %d", w.Code)
	}
}

func TestIndependentMinerPayouts(t *testing.T) {
	p, _ := core.ProfileFor("local")
	founder, _ := core.NewWallet()
	p.FounderAddress = founder.Address
	first, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	walletA, _ := core.NewWallet()
	walletB, _ := core.NewWallet()
	if err := first.ConfigureMining(MinerSettings{Address: walletA.Address, CPUPercent: 35}); err != nil {
		t.Fatal(err)
	}
	if err := second.ConfigureMining(MinerSettings{Address: walletB.Address, CPUPercent: 50}); err != nil {
		t.Fatal(err)
	}
	if first.minerAddress != walletA.Address || second.minerAddress != walletB.Address {
		t.Fatal("miner payout settings were not independent")
	}
	if err := first.ConfigureMining(MinerSettings{Address: "invalid", CPUPercent: 35}); err == nil {
		t.Fatal("invalid payout accepted")
	}
	if second.minerAddress != walletB.Address {
		t.Fatal("other miner payout changed")
	}
}

func TestListenerBoundaries(t *testing.T) {
	p, _ := core.ProfileFor("local")
	wallet, _ := core.NewWallet()
	p.FounderAddress = wallet.Address
	n, err := New(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, method, path, auth string
		handler                  http.Handler
		status                   int
	}{
		{"rpc requires auth", "GET", "/api/status", "", n.RPCHandler("test-secret"), 401},
		{"rpc wrong auth", "GET", "/api/status", "Bearer wrong", n.RPCHandler("test-secret"), 401},
		{"rpc rejects missing scheme", "GET", "/api/status", "test-secret", n.RPCHandler("test-secret"), 401},
		{"rpc auth", "GET", "/api/status", "Bearer test-secret", n.RPCHandler("test-secret"), 200},
		{"admin page has no secret", "GET", "/admin/miner", "", n.RPCHandler("test-secret"), 200},
		{"admin script", "GET", "/admin/assets/miner.js", "", n.RPCHandler("test-secret"), 200},
		{"admin still requires auth", "POST", "/api/mining/stop", "", n.RPCHandler("test-secret"), 401},
		{"empty token fails closed", "GET", "/api/status", "", n.RPCHandler(""), 401},
		{"peer no mining", "POST", "/api/mining/stop", "", n.PeerHandler(), 404},
		{"peer no registration", "POST", "/api/peers", "", n.PeerHandler(), 404},
		{"peer chain", "GET", "/api/chain", "", n.PeerHandler(), 200},
		{"public status", "GET", "/api/status", "", n.PublicHandler(), 200},
		{"public transactions", "GET", "/api/transactions", "", n.PublicHandler(), 200},
		{"public no admin", "GET", "/admin/miner", "", n.PublicHandler(), 404},
		{"public no session", "POST", "/admin/session", "", n.PublicHandler(), 404},
		{"public no mining", "POST", "/api/mining/stop", "", n.PublicHandler(), 404},
		{"public no tx submission", "POST", "/api/tx", "", n.PublicHandler(), 404},
		{"public no peer addresses", "GET", "/api/peers", "", n.PublicHandler(), 404},
		{"public no whole chain", "GET", "/api/chain", "", n.PublicHandler(), 404},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.path, strings.NewReader("{}"))
			req.Header.Set("Authorization", test.auth)
			response := httptest.NewRecorder()
			test.handler.ServeHTTP(response, req)
			if response.Code != test.status {
				t.Fatalf("got %d want %d", response.Code, test.status)
			}
		})
	}
}
