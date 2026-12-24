package role

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetHandler struct{ UOW ports.UnitOfWork }

func (h GetHandler) Handle(ctx context.Context, id s.ID) (Item, error) {
	var out Item
	if e := security.Require(ctx, "roles.read"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid role ID")
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Roles().GetByID(ctx, id)
		if e == nil {
			out = FromEntity(x)
		}
		return e
	})
	return out, e
}
