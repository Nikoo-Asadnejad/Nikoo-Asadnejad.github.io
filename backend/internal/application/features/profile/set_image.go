package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type SetImageHandler struct{ Transaction command.Transaction }

func (h SetImageHandler) Handle(ctx context.Context, in ImageFields, v int64) (int64, error) {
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
		x.Image = s.ImageReference{URL: in.URL, AltText: in.AltText, Width: in.Width, Height: in.Height}
		return w.Profiles().Save(ctx, x, v)
	})
	if e != nil {
		return 0, e
	}
	return v + 1, nil
}
