package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type DeleteHandler struct{ Transaction command.Transaction }

func (h DeleteHandler) Handle(ctx context.Context, id s.ID, expected int64) error {
	if e := security.Require(ctx, "cheat_sheets.delete"); e != nil {
		return e
	}
	publicChanged := false
	e := h.Transaction.ChangeIf(ctx, func(w ports.Work) error {
		if !id.Valid() {
			return s.Invalid("invalid ID")
		}
		x, e := w.CheatSheets().GetByID(ctx, id)
		if e != nil {
			return e
		}
		publicChanged = x.Status == s.Published
		if x.Version != expected {
			return s.ErrConflict
		}
		return w.CheatSheets().Delete(ctx, id, expected)
	}, func() bool { return publicChanged })
	return e
}
