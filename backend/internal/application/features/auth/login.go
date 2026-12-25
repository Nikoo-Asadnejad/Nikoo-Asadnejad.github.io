package auth

import (
	"context"
	"errors"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"strings"
	"time"
)

type LoginCommand struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type LoginUser struct {
	ID                 s.ID   `json:"id"`
	Username           string `json:"username"`
	DisplayName        string `json:"displayName"`
	MustChangePassword bool   `json:"mustChangePassword"`
}
type LoginResult struct {
	User          *LoginUser `json:"user,omitempty"`
	RefreshSecret string     `json:"-"`
	AccessToken   string     `json:"accessToken"`
	TokenType     string     `json:"tokenType"`
	ExpiresIn     int64      `json:"expiresIn"`
}
type LoginHandler struct {
	Store     Store
	Tokens    Tokens
	Passwords Passwords
	DummyHash string
	TTL       time.Duration
}

func (h LoginHandler) Handle(ctx context.Context, in LoginCommand) (LoginResult, error) {
	out := LoginResult{}
	if !user.ValidUsername(strings.TrimSpace(in.Username)) || in.Password == "" || len(in.Password) > 1024 {
		return out, s.Invalid("username and password required")
	}
	if h.Tokens == nil || h.Passwords == nil || h.Store == nil {
		return out, s.ErrUnavailable
	}
	u, e := h.Store.FindUser(ctx, user.Normalize(in.Username))
	if e != nil && !errors.Is(e, s.ErrNotFound) {
		return out, e
	}
	hash := h.DummyHash
	if u != nil {
		hash = u.PasswordHash
	}
	valid := h.Passwords.Verify(hash, in.Password)
	if !valid || u == nil || !u.Active {
		return out, s.ErrUnauthorized
	}
	ttl := h.TTL
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	id, e := h.Store.NextID(ctx)
	if e != nil {
		return out, e
	}
	claims := Claims{UserID: u.ID, SessionID: id, AuthVersion: u.AuthVersion, ExpiresAt: time.Now().UTC().Add(ttl)}
	token, e := h.Tokens.Issue(claims)
	if e != nil {
		return out, e
	}
	refresh, hash, e := NewRefresh()
	if e != nil {
		return out, e
	}
	if e = h.Store.CreateSession(ctx, Session{RefreshHash: hash, ID: claims.SessionID, UserID: u.ID, AuthVersion: u.AuthVersion, ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour)}); e != nil {
		return out, e
	}
	return LoginResult{User: &LoginUser{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, MustChangePassword: u.MustChangePassword}, RefreshSecret: refresh, AccessToken: token, TokenType: "Bearer", ExpiresIn: int64(ttl.Seconds())}, nil
}
