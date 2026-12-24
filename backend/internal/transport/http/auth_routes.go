package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	"net"
	"net/http"
	"strings"
)

type AuthEndpoints struct {
	Refresh       func(context.Context, string) (auth.LoginResult, error)
	CookieLogout  func(context.Context, string) error
	CSRFSecret    []byte
	SecureCookies bool
	Origins       []string
	Login         func(context.Context, auth.LoginCommand) (auth.LoginResult, error)
	Authenticate  func(context.Context, string) (security.Actor, error)
	Logout        func(context.Context) error
}

func (e AuthEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Refresh != nil {
		refreshLimiter := &limiter{entries: map[string]rateEntry{}}
		mux.HandleFunc("GET "+prefix+"/auth/csrf", e.csrf)
		mux.HandleFunc("POST "+prefix+"/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			if !refreshLimiter.allow(host) {
				w.Header().Set("Retry-After", "60")
				fail(w, r, 429, "rate_limited", "Try again later")
				return
			}
			if !e.checkCSRF(w, r) {
				return
			}
			cookie, err := r.Cookie("portfolio_refresh")
			if err != nil {
				fail(w, r, 401, "unauthorized", "Refresh proof required")
				return
			}
			out, err := e.Refresh(r.Context(), cookie.Value)
			if err != nil {
				e.setRefresh(w, r, "")
				report(w, r, err)
				return
			}
			e.setRefresh(w, r, out.RefreshSecret)
			write(w, 200, out)
		})
	}

	if e.Login != nil {
		lim := &limiter{entries: map[string]rateEntry{}}
		slots := make(chan struct{}, 2)
		mux.HandleFunc("POST "+prefix+"/auth/login", func(w http.ResponseWriter, r *http.Request) {
			if e.Refresh != nil && !e.checkCSRF(w, r) {
				return
			}
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			if !lim.allow("ip:" + host) {
				fail(w, r, 429, "rate_limited", "Try again later")
				return
			}
			in, ok := decodeAdmin[auth.LoginCommand](w, r)
			if !ok {
				return
			}
			if !lim.allow("user:" + strings.ToLower(strings.TrimSpace(in.Username))) {
				fail(w, r, 429, "rate_limited", "Try again later")
				return
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				fail(w, r, 429, "rate_limited", "Try again later")
				return
			}
			out, err := e.Login(r.Context(), in)
			if err != nil {
				report(w, r, err)
				return
			}
			if e.Refresh != nil {
				e.setRefresh(w, r, out.RefreshSecret)
			}
			write(w, 200, out)
		})
	}
	if e.CookieLogout != nil {
		mux.HandleFunc("POST "+prefix+"/auth/logout", func(w http.ResponseWriter, r *http.Request) {
			if !e.checkCSRF(w, r) {
				return
			}
			raw := ""
			if c, err := r.Cookie("portfolio_refresh"); err == nil {
				raw = c.Value
			}
			if err := e.CookieLogout(r.Context(), raw); err != nil {
				report(w, r, err)
				return
			}
			e.setRefresh(w, r, "")
			w.WriteHeader(204)
		})
	} else if e.Logout != nil {
		mux.HandleFunc("POST "+prefix+"/auth/logout", func(w http.ResponseWriter, r *http.Request) {
			if err := e.Logout(r.Context()); err != nil {
				report(w, r, err)
				return
			}
			w.WriteHeader(204)
		})
	}
}
func (e AuthEndpoints) authenticate(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	header := r.Header.Get("Authorization")
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		fail(w, r, 401, "unauthorized", "Bearer token required")
		return r, false
	}
	if e.Authenticate == nil {
		fail(w, r, 503, "unavailable", "Admin authentication is not configured")
		return r, false
	}
	actor, err := e.Authenticate(r.Context(), parts[1])
	if err != nil {
		report(w, r, err)
		return r, false
	}
	return r.WithContext(security.WithActor(r.Context(), actor)), true
}
