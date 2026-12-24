package user

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetHandler struct{ UOW ports.UnitOfWork }

func (h GetHandler) Handle(ctx context.Context, id s.ID) (Item, error) {
	var out Item
	if e := security.Require(ctx, "users.read"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid user ID")
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		u, e := w.Users().GetByID(ctx, id)
		if e == nil {
			out = FromEntity(u)
		}
		return e
	})
	return out, e
}
