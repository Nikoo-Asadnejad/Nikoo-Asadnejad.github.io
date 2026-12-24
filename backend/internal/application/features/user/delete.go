package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type DeleteHandler struct{ UOW ports.UnitOfWork }

func (h DeleteHandler) Handle(ctx context.Context, id s.ID, v int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "users.delete"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid user ID")
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		if e := w.LockIdentity(ctx); e != nil {
			return e
		}
		fresh, err := w.RefreshActor(ctx)
		if err != nil {
			return err
		}
		ctx = security.WithActor(ctx, fresh)
		if err = security.Require(ctx, "users.delete"); err != nil {
			return err
		}
		u, e := w.Users().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if u.Version != v {
			return s.ErrConflict
		}
		if u.Deleted {
			return s.ErrNotFound
		}
		u.Active = false
		u.Deleted = true
		u.RoleIDs = []s.ID{}
		u.AuthVersion++
		if e = validate(u); e != nil {
			return e
		}
		if e = w.Users().Save(ctx, u, v); e != nil {
			return e
		}
		if e = ensureOwner(ctx, w); e != nil {
			return e
		}
		u.Version = v + 1
		out = FromEntity(u)
		return w.RecordAudit(ctx)
	})
	return out, e
}
