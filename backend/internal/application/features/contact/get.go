package contact

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetHandler struct{ UOW ports.UnitOfWork }

func (h GetHandler) Handle(ctx context.Context, id s.ID) (Item, error) {
	var out Item
	if e := security.Require(ctx, "contacts.read"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid ID")
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Contacts().GetByID(ctx, id)
		if e == nil {
			out = dto(x)
		}
		return e
	})
	return out, e
}
