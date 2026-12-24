package auth

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type LogoutAllHandler struct{ UOW ports.UnitOfWork }

func (h LogoutAllHandler) Handle(ctx context.Context) error {
	a, e := security.Current(ctx)
	if e != nil {
		return e
	}
	return h.UOW.Within(ctx, func(w ports.Work) error {
		if e := w.LockIdentity(ctx); e != nil {
			return e
		}
		if _, e := w.RefreshActor(ctx); e != nil {
			return e
		}
		u, e := w.Users().GetByID(ctx, a.ID)
		if e != nil {
			return e
		}
		v := u.Version
		u.AuthVersion++
		if e := w.Users().Save(ctx, u, v); e != nil {
			return e
		}
		return w.RecordAudit(ctx)
	})
}
