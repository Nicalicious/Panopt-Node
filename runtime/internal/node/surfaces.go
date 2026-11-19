package node

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// RPCHandler protects local management. The caller must load a random secret
// from a private file; it is never included in public status or chain data.
func (n *Node) RPCHandler(token string) http.Handler {
	next := n.Handler()
	admin := n.adminPageHandler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (r.URL.Path == "/admin/miner" || strings.HasPrefix(r.URL.Path, "/admin/assets/")) {
			admin.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/admin/session" {
			handleAdminSession(w, r, token)
			return
		}
		supplied := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		bearerOK := token != "" && strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") && subtle.ConstantTimeCompare([]byte(supplied), []byte(token)) == 1
		cookieOK := token != "" && validAdminCookie(r, token)
		cookieRoute := (r.Method == http.MethodGet && r.URL.Path == "/api/status") ||
			(r.Method == http.MethodPost && (r.URL.Path == "/api/mining/start" || r.URL.Path == "/api/mining/stop" || r.URL.Path == "/api/mining/config"))
		if !bearerOK && (!cookieOK || !cookieRoute || (r.Method == http.MethodPost && !sameAdminOrigin(r))) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// PeerHandler intentionally excludes peer administration and mining controls.
// It remains experimental HTTP relay; do not treat it as hardened public P2P.
func (n *Node) PeerHandler() http.Handler {
	next := n.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed := (r.Method == http.MethodGet && (r.URL.Path == "/api/chain" || r.URL.Path == "/api/status")) ||
			(r.Method == http.MethodPost && (r.URL.Path == "/api/tx" || r.URL.Path == "/api/block"))
		if !allowed {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// PublicHandler exposes only read-only explorer data, without an RPC proxy.
func (n *Node) PublicHandler() http.Handler { return n.WebsiteHandler() }
