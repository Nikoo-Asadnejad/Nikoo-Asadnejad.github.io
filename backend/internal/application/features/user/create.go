package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
)

type CreateHandler struct {
	UOW       ports.UnitOfWork
	Passwords Hasher
}

func (h CreateHandler) Handle(ctx context.Context, in CreateCommand) (Item, error) {
	var out Item
	if e := security.Require(ctx, "users.create"); e != nil {
		return out, e
	}
	hash, e := h.Passwords.Hash(in.Password)
	if e != nil {
		return out, e
	}
	if in.Status == "" {
		in.Status = "Active"
	}
	e = h.UOW.Within(ctx, func(w ports.Work) error {
		if e := w.LockIdentity(ctx); e != nil {
			return e
		}
		fresh, err := w.RefreshActor(ctx)
		if err != nil {
			return err
		}
		ctx = security.WithActor(ctx, fresh)
		if err = security.Require(ctx, "users.create"); err != nil {
			return err
		}
		if len(in.RoleIDs) > 0 {
			if e := roles(ctx, w, in.RoleIDs); e != nil {
				return e
			}
		}
		id, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		u := &domain.User{Root: s.NewRoot(id), PasswordHash: hash, AuthVersion: 1, RoleIDs: in.RoleIDs, MustChangePassword: true}
		if e = in.Fields.apply(u); e != nil {
			return e
		}
		if e = validate(u); e != nil {
			return e
		}
		if e := w.Users().Add(ctx, u); e != nil {
			return e
		}
		out = FromEntity(u)
		return w.RecordAudit(ctx)
	})
	return out, e
}
