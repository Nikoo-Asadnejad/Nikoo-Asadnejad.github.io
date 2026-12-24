package auth

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type LogoutHandler struct{ Store Store }

func (h LogoutHandler) Handle(ctx context.Context) error {
	a, e := security.Current(ctx)
	if e != nil {
		return e
	}
	return h.Store.RevokeSession(ctx, a.SessionID)
}
