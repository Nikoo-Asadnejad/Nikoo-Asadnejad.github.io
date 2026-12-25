package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/inquiry"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type CreateHandler struct{ Transaction command.Transaction }

func (h CreateHandler) Handle(ctx context.Context, input Fields) (Item, error) {
	var out Item
	if e := security.Require(ctx, "inquiries.create"); e != nil {
		return out, e
	}
	e := h.Transaction.UOW.Within(ctx, func(w ports.Work) error {
		id, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		x := input.entity(s.NewRoot(id))
		if x.Status == "" {
			x.Status = domain.New
		}
		if e := w.Inquiries().Add(ctx, x); e != nil {
			return e
		}
		out = FromEntity(x)
		return nil
	})
	return out, e
}
