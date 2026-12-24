package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type ResetPasswordCommand struct {
	Password string `json:"password"`
}
type ResetPasswordHandler struct {
	UOW       ports.UnitOfWork
	Passwords Hasher
}

func (h ResetPasswordHandler) Handle(ctx context.Context, id s.ID, in ResetPasswordCommand, v int64) (Item, error) {
	if !id.Valid() {
		return Item{}, s.Invalid("invalid user ID")
	}
	var out Item
	if e := security.Require(ctx, "users.reset_password"); e != nil {
		return out, e
	}
	hash, e := h.Passwords.Hash(in.Password)
	if e != nil {
		return out, e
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
		if err = security.Require(ctx, "users.reset_password"); err != nil {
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
		u.PasswordHash = hash
		u.MustChangePassword = true
		u.AuthVersion++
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
