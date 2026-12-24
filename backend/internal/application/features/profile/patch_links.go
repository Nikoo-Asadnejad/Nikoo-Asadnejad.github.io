package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PatchLinksCommand struct {
	Add    []s.ID `json:"add"`
	Remove []s.ID `json:"remove"`
}
type PatchLinksHandler struct{ Transaction command.Transaction }

func (h PatchLinksHandler) Handle(ctx context.Context, in PatchLinksCommand, expected int64) (int64, error) {
	if e := security.Require(ctx, "profile.update"); e != nil {
		return 0, e
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		x, e := w.Profiles().Get(ctx)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		if len(in.Add) == 0 && len(in.Remove) == 0 {
			return s.Invalid("empty reference patch")
		}
		if _, e := s.PatchReferences(nil, in.Add, in.Remove); e != nil {
			return e
		}
		if e = command.EnsureLinks(ctx, w, in.Add); e != nil {
			return e
		}
		ids, e := s.PatchReferences(x.LinkIDs, in.Add, in.Remove)
		if e != nil {
			return e
		}
		x.LinkIDs = ids
		return w.Profiles().Save(ctx, x, expected)
	})
	if e != nil {
		return 0, e
	}
	return expected + 1, nil
}
