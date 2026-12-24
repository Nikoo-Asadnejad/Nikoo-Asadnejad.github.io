package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type SetHighlightsHandler struct{ Transaction command.Transaction }

func (h SetHighlightsHandler) Handle(ctx context.Context, ids []s.ID, v int64) (int64, error) {
	if e := security.Require(ctx, "profile.update"); e != nil {
		return 0, e
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		x, e := w.Profiles().Get(ctx)
		if e != nil {
			return e
		}
		if x.Version != v {
			return s.ErrConflict
		}
		if e = command.EnsureSkills(ctx, w, ids); e != nil {
			return e
		}
		if e = x.SetHighlights(ids); e != nil {
			return e
		}
		return w.Profiles().Save(ctx, x, v)
	})
	if e != nil {
		return 0, e
	}
	return v + 1, nil
}
