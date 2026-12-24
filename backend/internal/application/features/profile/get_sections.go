package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetSectionsHandler struct{ UOW ports.UnitOfWork }

func (h GetSectionsHandler) Handle(ctx context.Context) (Sections, error) {
	var out Sections
	if e := security.Require(ctx, "profile.read"); e != nil {
		return out, e
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Profiles().Get(ctx)
		if e != nil {
			return e
		}
		out = Sections{Version: x.Version, Image: ImageFields{x.Image.URL, x.Image.AltText, x.Image.Width, x.Image.Height}, HighlightSkillIDs: append([]s.ID{}, x.HighlightSkillIDs...)}
		return nil
	})
	return out, e
}
