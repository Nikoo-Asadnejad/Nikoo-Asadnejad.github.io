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
	if e := security.Require(ctx, "profile.delete"); e != nil {
		return e
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		if !id.Valid() {
			return s.Invalid("invalid ID")
		}
		x, e := w.Profiles().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		return w.Profiles().Delete(ctx, id, expected)
	})
	return e
}
