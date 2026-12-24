package admin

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
	if e := security.Require(ctx, "inquiries.update"); e != nil {
		return out, e
	}
	e := h.Transaction.UOW.Within(ctx, func(w ports.Work) error {
		if !id.Valid() {
			return s.Invalid("invalid ID")
		}
		x, e := w.Inquiries().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		next := input.entity(x.Root)
		x = next
		if e := w.Inquiries().Save(ctx, x, expected); e != nil {
			return e
		}
		x.Version = expected + 1
		out = FromEntity(x)
		return nil
	})
	return out, e
}
