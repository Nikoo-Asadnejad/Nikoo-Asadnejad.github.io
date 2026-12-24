package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type RoleSelection struct {
	RoleIDs []s.ID `json:"roleIds"`
}
type AssignRolesHandler struct{ UOW ports.UnitOfWork }

func (h AssignRolesHandler) Handle(ctx context.Context, id s.ID, in RoleSelection, v int64) (Item, error) {
	if in.RoleIDs == nil {
		return Item{}, s.Invalid("explicit selection array required")
	}
	var out Item
	if e := security.Require(ctx, "users.assign_roles"); e != nil {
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
		if err = security.Require(ctx, "users.assign_roles"); err != nil {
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
			return s.ErrConflict
		}
		if e := roles(ctx, w, in.RoleIDs); e != nil {
			return e
		}
		u.RoleIDs = in.RoleIDs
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
