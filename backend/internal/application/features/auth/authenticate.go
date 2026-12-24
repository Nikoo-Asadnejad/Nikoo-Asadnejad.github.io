package auth

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type AuthenticateHandler struct {
	Tokens Tokens
	Store  Store
}

func (h AuthenticateHandler) Handle(ctx context.Context, token string) (security.Actor, error) {
	if token == "" {
		return security.Actor{}, s.ErrUnauthorized
	}
	if h.Tokens == nil || h.Store == nil {
		return security.Actor{}, s.ErrUnavailable
	}
	c, e := h.Tokens.Verify(token)
	if e != nil {
		return security.Actor{}, s.ErrUnauthorized
	}
	return h.Store.SessionActor(ctx, c)
}
