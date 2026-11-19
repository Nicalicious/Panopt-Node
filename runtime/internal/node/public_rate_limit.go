package node

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// publicRateLimiter bounds API requests by the verified client address. The
// handler resolves forwarded addresses only from configured trusted proxies.
type publicRateLimiter struct {
	mu      sync.Mutex
	clients map[string]publicRateClient
	lastGC  time.Time
}

type publicRateClient struct {
	tokens float64
	seen   time.Time
}

const (
	publicRatePerSecond = 1.0
	publicRateBurst     = 50.0
	publicRateMaxPeers  = 4096
)

func (l *publicRateLimiter) allow(remote string, cost float64, now time.Time) (bool, int) {
	host, _, err := net.SplitHostPort(remote)
	if err != nil || net.ParseIP(host) == nil {
		return false, 1
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.clients == nil {
		l.clients = make(map[string]publicRateClient)
	}
	if now.Sub(l.lastGC) >= time.Minute {
		for peer, state := range l.clients {
			if now.Sub(state.seen) > 2*time.Minute {
				delete(l.clients, peer)
			}
		}
		l.lastGC = now
	}
	state, found := l.clients[host]
	if !found {
		if len(l.clients) >= publicRateMaxPeers {
			return false, 1
		}
		state.tokens = publicRateBurst
	} else {
		elapsed := now.Sub(state.seen).Seconds()
		if elapsed > 0 {
			state.tokens += elapsed * publicRatePerSecond
			if state.tokens > publicRateBurst {
				state.tokens = publicRateBurst
			}
		}
	}
	state.seen = now
	if state.tokens < cost {
		l.clients[host] = state
		wait := int((cost - state.tokens) / publicRatePerSecond)
		if float64(wait)*publicRatePerSecond < cost-state.tokens {
			wait++
		}
		if wait < 1 {
			wait = 1
		}
		return false, wait
	}
	state.tokens -= cost
	l.clients[host] = state
	return true, 0
}

func publicRateLimit(n *Node, l *publicRateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) < 5 || r.URL.Path[:5] != "/api/" {
			next.ServeHTTP(w, r)
			return
		}
		cost := 1.0
		if r.URL.Path == "/api/explorer/lookup" {
			cost = 5
		}
		client, ok := n.clientIP(r)
		if !ok {
			sendJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid client address."})
			return
		}
		allowed, retry := l.allow(net.JoinHostPort(client.String(), "0"), cost, time.Now())
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retry))
			sendJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Public API rate limit reached; retry shortly."})
			return
		}
		next.ServeHTTP(w, r)
	})
}
