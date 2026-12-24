package role

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type DeleteHandler struct{ UOW ports.UnitOfWork }

func (h DeleteHandler) Handle(ctx context.Context, id s.ID, v int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "roles.delete"); e != nil {
		return out, e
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
		if err = security.Require(ctx, "roles.delete"); err != nil {
			return err
		}
		if !id.Valid() {
			return s.Invalid("invalid role ID")
		}
		x, e := w.Roles().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if x.Version != v {
			return s.ErrConflict
		}
		if x.IsSystem {
			return s.ErrConflict
		}
		if e := w.Roles().Delete(ctx, id, v); e != nil {
			return e
		}
		return w.RecordAudit(ctx)
	})
	return out, e
}
