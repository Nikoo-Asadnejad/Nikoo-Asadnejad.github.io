package auth

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PasswordCommand struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}
type PasswordHasher interface{ Hash(string) (string, error) }
type ChangePasswordHandler struct {
	UOW       ports.UnitOfWork
	Passwords Passwords
	Hasher    PasswordHasher
}

func (h ChangePasswordHandler) Handle(ctx context.Context, in PasswordCommand) error {
	a, e := security.Current(ctx)
	if e != nil {
		return e
	}
	if in.CurrentPassword == "" || len(in.CurrentPassword) > 1024 {
		return s.Invalid("current password required")
	}
	var hash string
	var version int64
	e = h.UOW.Within(ctx, func(w ports.Work) error {
		u, e := w.Users().GetByID(ctx, a.ID)
		if e == nil {
			hash = u.PasswordHash
			version = u.Version
		}
		return e
	})
	if e != nil {
		return e
	}
	if !h.Passwords.Verify(hash, in.CurrentPassword) {
		return s.ErrUnauthorized
	}
	next, e := h.Hasher.Hash(in.NewPassword)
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
		if u.Version != version || u.PasswordHash != hash {
			return s.ErrConflict
		}
		u.PasswordHash = next
		u.AuthVersion++
		u.MustChangePassword = false
		if e := w.Users().Save(ctx, u, version); e != nil {
			return e
		}
		return w.RecordAudit(ctx)
	})
}
