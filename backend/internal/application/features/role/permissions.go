package role

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type SetPermissionsHandler struct{ UOW ports.UnitOfWork }

func (h SetPermissionsHandler) Handle(ctx context.Context, id s.ID, in PermissionSelection, v int64) (Item, error) {
	if in.PermissionCodes == nil {
		return Item{}, s.Invalid("explicit selection array required")
	}
	var out Item
	if e := security.Require(ctx, "roles.update"); e != nil {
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
		if err = security.Require(ctx, "roles.update"); err != nil {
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
		if e := security.Grant(ctx, in.PermissionCodes); e != nil {
			return e
		}
		x.PermissionCodes = in.PermissionCodes
		if e := x.Validate(); e != nil {
			return e
		}
		if e := w.Roles().Save(ctx, x, v); e != nil {
			return e
		}
		x.Version = v + 1
		out = FromEntity(x)
		return w.RecordAudit(ctx)
	})
	return out, e
}
