package node

import (
	"embed"
	"io/fs"
	"net/http"
)

// The admin page itself contains no secrets. Login exchanges the same token
// used by panoptctl for a signed browser cookie; the token is not persisted
// by page JavaScript. Host TLS and LAN firewall rules protect the listener.
//
//go:embed admin
var adminFiles embed.FS

func (n *Node) adminPageHandler() http.Handler {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(adminFiles, "admin/assets")
	mux.Handle("GET /admin/assets/", http.StripPrefix("/admin/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("GET /admin/miner", func(w http.ResponseWriter, r *http.Request) {
		content, _ := adminFiles.ReadFile("admin/miner.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		mux.ServeHTTP(w, r)
	})
}
