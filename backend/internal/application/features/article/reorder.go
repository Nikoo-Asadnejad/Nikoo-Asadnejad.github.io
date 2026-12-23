package article

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
)

type ReorderHandler struct{ Transaction command.Transaction }

func (c ReorderHandler) Handle(ctx context.Context, changes []command.OrderChange) error {
	if e := command.ValidateOrder(changes); e != nil {
		return e
	}
	return c.Transaction.Change(ctx, func(w ports.Work) error {
		for _, item := range changes {
			x, e := w.Articles().GetByID(ctx, item.ID)
			if e != nil {
				return e
			}
			if e = x.SetDisplayOrder(item.DisplayOrder); e != nil {
				return e
			}
			if e = x.SetFeaturedOrder(item.FeaturedOrder); e != nil {
				return e
			}
			if e = w.Articles().Save(ctx, x, item.ExpectedVersion); e != nil {
				return e
			}
		}
		return nil
	})
}
