package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PublishHandler struct{ Transaction command.Transaction }

func (h PublishHandler) Handle(ctx context.Context, id s.ID, expected int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "articles.publish"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid ID")
	}
	publicChanged := false
	e := h.Transaction.ChangeIf(ctx, func(w ports.Work) error {
		x, e := w.Articles().GetByID(ctx, id)
		if e != nil {
			return e
		}
		publicChanged = x.Status == s.Published
		if x.Version != expected {
			return s.ErrConflict
		}
		previous := *x
		if e := x.Publish(); e != nil {
			return e
		}
		x.TrackContentChange(&previous)
		if e = w.Articles().Save(ctx, x, expected); e != nil {
			return e
		}
		x.Version = expected + 1
		publicChanged = publicChanged || x.Status == s.Published
		out = FromEntity(x)
		return nil
	}, func() bool { return publicChanged })
	return out, e
}
