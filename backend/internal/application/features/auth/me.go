package auth

import (
	"context"
	userview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/user"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type Me struct {
	User        userview.Item `json:"user"`
	Permissions []string      `json:"permissions"`
}
type MeHandler struct{ UOW ports.UnitOfWork }

func (h MeHandler) Handle(ctx context.Context) (Me, error) {
	var out Me
	a, e := security.Current(ctx)
	if e != nil {
		return out, e
	}
	e = h.UOW.Within(ctx, func(w ports.Work) error {
		u, e := w.Users().GetByID(ctx, a.ID)
		if e == nil {
			out = Me{User: userview.FromEntity(u), Permissions: append([]string{}, a.Permissions...)}
		}
		return e
	})
	return out, e
}
