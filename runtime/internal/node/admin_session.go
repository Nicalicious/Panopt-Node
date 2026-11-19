package node

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func adminCookieName(host string) string {
	sum := sha256.Sum256([]byte(host))
	return "panopt_admin_" + hex.EncodeToString(sum[:6])
}

func sameAdminOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == "https://"+r.Host
}

func adminSignature(token, expiry string) []byte {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("panopt-admin-v1:" + expiry))
	return mac.Sum(nil)
}

func validAdminCookie(r *http.Request, token string) bool {
	cookie, err := r.Cookie(adminCookieName(r.Host))
	if err != nil || len(cookie.Value) > 160 {
		return false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return false
	}
	expiry, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || expiry <= time.Now().Unix() || expiry > time.Now().Add(31*24*time.Hour).Unix() {
		return false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	return err == nil && hmac.Equal(signature, adminSignature(token, parts[0]))
}

func handleAdminSession(w http.ResponseWriter, r *http.Request, token string) {
	w.Header().Set("Cache-Control", "no-store")
	if !sameAdminOrigin(r) {
		http.Error(w, "invalid origin", http.StatusForbidden)
		return
	}
	switch r.Method {
	case http.MethodPost:
		supplied := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || subtle.ConstantTimeCompare([]byte(supplied), []byte(token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var options struct {
			Remember bool `json:"remember"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if err := json.NewDecoder(r.Body).Decode(&options); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		duration := 12 * time.Hour
		if options.Remember {
			duration = 30 * 24 * time.Hour
		}
		expiry := strconv.FormatInt(time.Now().Add(duration).Unix(), 10)
		cookie := &http.Cookie{Name: adminCookieName(r.Host), Value: expiry + "." + base64.RawURLEncoding.EncodeToString(adminSignature(token, expiry)), Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}
		if options.Remember {
			cookie.MaxAge = int(duration.Seconds())
		}
		http.SetCookie(w, cookie)
		w.WriteHeader(http.StatusNoContent)
	case http.MethodDelete:
		http.SetCookie(w, &http.Cookie{Name: adminCookieName(r.Host), Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "POST, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
