package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type LinkReferences struct {
	Version int64  `json:"version"`
	LinkIDs []s.ID `json:"linkIds"`
}
type GetLinkReferencesHandler struct{ UOW ports.UnitOfWork }

func (h GetLinkReferencesHandler) Handle(ctx context.Context) (LinkReferences, error) {
	var out LinkReferences
	if e := security.Require(ctx, "profile.read"); e != nil {
		return out, e
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Profiles().Get(ctx)
		if e == nil {
			out = LinkReferences{Version: x.Version, LinkIDs: append([]s.ID{}, x.LinkIDs...)}
		}
		return e
	})
	return out, e
}
