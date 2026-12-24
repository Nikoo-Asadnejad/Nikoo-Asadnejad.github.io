package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type UpdateHandler struct{ UOW ports.UnitOfWork }

func (h UpdateHandler) Handle(ctx context.Context, id s.ID, in Fields, v int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "users.update"); e != nil {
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
		if err = security.Require(ctx, "users.update"); err != nil {
			return err
		}
		u, e := w.Users().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if u.Version != v {
			return s.ErrConflict
		}
		if e := in.apply(u); e != nil {
			return e
		}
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
