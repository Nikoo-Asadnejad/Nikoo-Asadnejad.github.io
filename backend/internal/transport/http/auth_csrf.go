package httpapi

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
	"time"
)

const authPath = "/api/v1/admin/auth"

func (e AuthEndpoints) secureCookies(r *http.Request) bool { return e.SecureCookies || r.TLS != nil }
func (e AuthEndpoints) csrf(w http.ResponseWriter, r *http.Request) {
	if len(e.CSRFSecret) < 32 {
		fail(w, r, 503, "unavailable", "CSRF configuration required")
		return
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		report(w, r, err)
		return
	}
	value := base64.RawURLEncoding.EncodeToString(b)
	mac := hmac.New(sha256.New, e.CSRFSecret)
	_, _ = mac.Write([]byte(value))
	token := value + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	http.SetCookie(w, &http.Cookie{Name: "portfolio_csrf", Value: token, Path: authPath, HttpOnly: true, Secure: e.secureCookies(r), SameSite: http.SameSiteStrictMode, MaxAge: 86400})
	write(w, 200, map[string]string{"csrfToken": token})
}
func (e AuthEndpoints) checkCSRF(w http.ResponseWriter, r *http.Request) bool {
	if len(e.CSRFSecret) < 32 {
		fail(w, r, 503, "unavailable", "CSRF configuration required")
		return false
	}
	origin := r.Header.Get("Origin")
	allowed := false
	for _, a := range e.Origins {
		if a == origin {
			allowed = true
		}
	}
	if !allowed {
		fail(w, r, 403, "forbidden", "Allowed Origin required")
		return false
	}
	cookie, err := r.Cookie("portfolio_csrf")
	header := r.Header.Get("X-CSRF-Token")
	if err != nil || len(header) > 200 || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
		fail(w, r, 403, "forbidden", "Invalid CSRF proof")
		return false
	}
	parts := strings.Split(header, ".")
	if len(parts) != 2 {
		fail(w, r, 403, "forbidden", "Invalid CSRF proof")
		return false
	}
	mac := hmac.New(sha256.New, e.CSRFSecret)
	_, _ = mac.Write([]byte(parts[0]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		fail(w, r, 403, "forbidden", "Invalid CSRF proof")
		return false
	}
	return true
}
func (e AuthEndpoints) setRefresh(w http.ResponseWriter, r *http.Request, raw string) {
	age := 7 * 24 * 3600
	expiry := time.Now().Add(7 * 24 * time.Hour)
	if raw == "" {
		age = -1
		expiry = time.Unix(1, 0)
	}
	http.SetCookie(w, &http.Cookie{Name: "portfolio_refresh", Value: raw, Path: authPath, HttpOnly: true, Secure: e.secureCookies(r), SameSite: http.SameSiteStrictMode, MaxAge: age, Expires: expiry})
}
