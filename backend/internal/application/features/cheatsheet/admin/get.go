package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetHandler struct{ UOW ports.UnitOfWork }

func (h GetHandler) Handle(ctx context.Context, id s.ID) (Item, error) {
	var out Item
	if e := security.Require(ctx, "cheat_sheets.read"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid ID")
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.CheatSheets().GetByID(ctx, id)
		if e == nil {
			out = FromEntity(x)
		}
		return e
	})
	return out, e
}
