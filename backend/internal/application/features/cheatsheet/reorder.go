package cheatsheet

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type ReorderHandler struct{ Transaction command.Transaction }

func (c ReorderHandler) Handle(ctx context.Context, changes []command.OrderChange) error {
	if e := command.ValidateOrder(changes); e != nil {
		return e
	}
	publicChanged := false
	return c.Transaction.ChangeIf(ctx, func(w ports.Work) error {
		for _, item := range changes {
			if item.FeaturedOrder != nil {
				return s.Invalid("cheat sheets have no featured order")
			}
			x, e := w.CheatSheets().GetByID(ctx, item.ID)
			if e != nil {
				return e
			}
			publicChanged = publicChanged || x.Status == s.Published
			if e = x.SetDisplayOrder(item.DisplayOrder); e != nil {
				return e
			}
			if e = w.CheatSheets().Save(ctx, x, item.ExpectedVersion); e != nil {
				return e
			}
		}
		return nil
	}, func() bool { return publicChanged })
}
