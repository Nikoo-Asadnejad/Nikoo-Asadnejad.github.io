package contact

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type CreateHandler struct{ Transaction command.Transaction }

func (h CreateHandler) Handle(ctx context.Context, input Fields) (Item, error) {
	var out Item
	if e := security.Require(ctx, "contacts.create"); e != nil {
		return out, e
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		id, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		x := input.entity(s.NewRoot(id))
		if e := x.Validate(); e != nil {
			return e
		}
		if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
			return e
		}
		if e := w.Contacts().Add(ctx, x); e != nil {
			return e
		}
		out = dto(x)
		return nil
	})
	return out, e
}
