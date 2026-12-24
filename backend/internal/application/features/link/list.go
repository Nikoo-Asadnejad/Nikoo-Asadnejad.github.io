package link

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type ListReader interface {
	ListLinks(context.Context, query.Filter) (query.Page[Item], error)
}
type ListHandler struct{ Reader ListReader }

func (h ListHandler) Handle(ctx context.Context, f query.Filter) (query.Page[Item], error) {
	if e := security.Require(ctx, "links.read"); e != nil {
		return query.Page[Item]{}, e
	}
	normalized, e := f.Normalize()
	if e != nil {
		return query.Page[Item]{}, e
	}
	return h.Reader.ListLinks(ctx, normalized)
}
