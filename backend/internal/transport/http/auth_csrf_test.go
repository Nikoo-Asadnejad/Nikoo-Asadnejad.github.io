package httpapi

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCookieAuthenticationRequiresOriginAndBoundCsrf(t *testing.T) {
	loginCalls, refreshCalls, logoutCalls := 0, 0, 0
	secret := strings.Repeat("s", 32)
	cfg := Config{AllowedOrigins: []string{"https://admin.example"}, Auth: AuthEndpoints{Origins: []string{"https://admin.example"}, CSRFSecret: []byte(secret), SecureCookies: true, Login: func(context.Context, auth.LoginCommand) (auth.LoginResult, error) {
		loginCalls++
		return auth.LoginResult{AccessToken: "access", RefreshSecret: strings.Repeat("a", 43), TokenType: "Bearer", ExpiresIn: 900}, nil
	}, Refresh: func(context.Context, string) (auth.LoginResult, error) {
		refreshCalls++
		return auth.LoginResult{AccessToken: "new-access", RefreshSecret: strings.Repeat("b", 43), TokenType: "Bearer", ExpiresIn: 900}, nil
	}, CookieLogout: func(context.Context, string) error { logoutCalls++; return nil }}}
	handler := New(cfg)
	bootstrap := httptest.NewRecorder()
	handler.ServeHTTP(bootstrap, httptest.NewRequest("GET", authPath+"/csrf", nil))
	if bootstrap.Code != 200 {
		t.Fatal(bootstrap.Body.String())
	}
	cookies := bootstrap.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].Path != authPath {
		t.Fatal("unsafe CSRF cookie")
	}
	var proof map[string]string
	_ = json.Unmarshal(bootstrap.Body.Bytes(), &proof)
	call := func(path, origin, csrf string, withCookie bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", authPath+path, strings.NewReader(`{"username":"owner","password":"password"}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf)
		if withCookie {
			req.AddCookie(cookies[0])
			req.AddCookie(&http.Cookie{Name: "portfolio_refresh", Value: strings.Repeat("a", 43)})
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		return out
	}
	for _, origin := range []string{"", "https://evil.example"} {
		if got := call("/login", origin, proof["csrfToken"], true); got.Code != 403 {
			t.Fatal("origin bypass", got.Code)
		}
	}
	if got := call("/login", "https://admin.example", "bad", true); got.Code != 403 {
		t.Fatal("CSRF bypass")
	}
	if loginCalls != 0 {
		t.Fatal("invalid requests reached password verification")
	}
	got := call("/login", "https://admin.example", proof["csrfToken"], true)
	if got.Code != 200 || loginCalls != 1 {
		t.Fatal(got.Code, got.Body.String())
	}
	if strings.Contains(got.Body.String(), strings.Repeat("a", 43)) {
		t.Fatal("refresh secret leaked in JSON")
	}
	refreshCookie := got.Result().Cookies()[0]
	if !refreshCookie.HttpOnly || !refreshCookie.Secure || refreshCookie.SameSite != http.SameSiteStrictMode || refreshCookie.Path != authPath {
		t.Fatal("unsafe refresh cookie")
	}
	got = call("/refresh", "https://admin.example", proof["csrfToken"], true)
	if got.Code != 200 || refreshCalls != 1 || got.Result().Cookies()[0].Value != strings.Repeat("b", 43) {
		t.Fatal("rotation cookie missing")
	}
	got = call("/logout", "https://admin.example", proof["csrfToken"], true)
	if got.Code != 204 || logoutCalls != 1 || got.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal("logout requires expired bearer or did not clear cookie")
	}
}
