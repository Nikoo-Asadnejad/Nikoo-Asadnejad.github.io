package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

func (h GetHandler) Current(ctx context.Context) (Item, error) {
	var out Item
	if e := security.Require(ctx, "profile.read"); e != nil {
		return out, e
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Profiles().Get(ctx)
		if e == nil {
			out = FromEntity(x)
		}
		return e
	})
	return out, e
}
