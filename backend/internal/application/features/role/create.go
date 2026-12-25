package role

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/role"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type CreateHandler struct{ UOW ports.UnitOfWork }

func (h CreateHandler) Handle(ctx context.Context, in CreateCommand) (Item, error) {
	var out Item
	if e := security.Require(ctx, "roles.create"); e != nil {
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
		if err = security.Require(ctx, "roles.create"); err != nil {
			return err
		}
		id, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		x := &domain.Role{Root: s.NewRoot(id), Name: in.Name, Description: in.Description, PermissionCodes: in.PermissionCodes}
		if e := security.Grant(ctx, in.PermissionCodes); e != nil {
			return e
		}
		if e := x.Validate(); e != nil {
			return e
		}
		if e := w.Roles().Add(ctx, x); e != nil {
			return e
		}
		out = FromEntity(x)
		return w.RecordAudit(ctx)
	})
	return out, e
}
