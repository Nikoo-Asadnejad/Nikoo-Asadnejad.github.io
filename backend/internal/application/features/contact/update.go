package contact

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type UpdateHandler struct{ Transaction command.Transaction }

func (h UpdateHandler) Handle(ctx context.Context, id s.ID, input Fields, expected int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "contacts.update"); e != nil {
		return out, e
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		x, e := w.Contacts().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		x = input.entity(x.Root)
		if e := x.Validate(); e != nil {
			return e
		}
		if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
			return e
		}
		if e := w.Contacts().Save(ctx, x, expected); e != nil {
			return e
		}
		x.Version = expected + 1
		out = dto(x)
		return nil
	})
	return out, e
}
