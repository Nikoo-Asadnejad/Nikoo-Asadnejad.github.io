package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"time"
)

func NewRefresh() (string, string, error) {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", "", e
	}
	raw := base64.RawURLEncoding.EncodeToString(b)
	return raw, RefreshHash(raw), nil
}
func RefreshHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type RefreshStore interface {
	RotateRefresh(context.Context, string, string) (Claims, error)
	RevokeRefresh(context.Context, string) error
}
type RefreshHandler struct {
	Store  RefreshStore
	Tokens Tokens
}

func (h RefreshHandler) Handle(ctx context.Context, raw string) (LoginResult, error) {
	var out LoginResult
	if len(raw) != 43 {
		return out, s.ErrUnauthorized
	}
	if h.Tokens == nil {
		return out, s.ErrUnavailable
	}
	next, hash, e := NewRefresh()
	if e != nil {
		return out, e
	}
	claims, e := h.Store.RotateRefresh(ctx, RefreshHash(raw), hash)
	if e != nil {
		return out, e
	}
	claims.ExpiresAt = time.Now().UTC().Add(15 * time.Minute)
	token, e := h.Tokens.Issue(claims)
	if e != nil {
		return out, e
	}
	return LoginResult{AccessToken: token, TokenType: "Bearer", ExpiresIn: 900, RefreshSecret: next}, nil
}

type CookieLogoutHandler struct{ Store RefreshStore }

func (h CookieLogoutHandler) Handle(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	if len(raw) != 43 {
		return nil
	}
	return h.Store.RevokeRefresh(ctx, RefreshHash(raw))
}
