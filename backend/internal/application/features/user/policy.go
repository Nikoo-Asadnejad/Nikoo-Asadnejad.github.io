package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"net/mail"
)

func validate(u *domain.User) error {
	if e := u.Validate(); e != nil {
		return e
	}
	if len(u.DisplayName) > 160 {
		return s.Invalid("display name too long")
	}
	if u.Email != "" {
		a, e := mail.ParseAddress(u.Email)
		if e != nil || a.Address != u.Email || len(u.Email) > 254 {
			return s.Invalid("invalid contact email")
		}
	}
	return nil
}
func roles(ctx context.Context, w ports.Work, ids []s.ID) error {
	if e := security.Require(ctx, "users.assign_roles"); e != nil {
		return e
	}
	if !s.UniqueIDs(ids) {
		return s.Invalid("invalid roles")
	}
	actor, e := security.Current(ctx)
	if e != nil {
		return e
	}
	all := map[string]bool{}
	for _, id := range ids {
		r, e := w.Roles().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if id == s.StableID("role:Owner") && !actor.IsOwner {
			return s.ErrForbidden
		}
		for _, p := range r.PermissionCodes {
			all[p] = true
		}
	}
	codes := []string{}
	for p := range all {
		codes = append(codes, p)
	}
	return security.Grant(ctx, codes)
}
func ensureOwner(ctx context.Context, w ports.Work) error {
	count, e := w.ActiveOwnerCount(ctx)
	if e != nil {
		return e
	}
	if count < 1 {
		return s.ErrConflict
	}
	return nil
}
