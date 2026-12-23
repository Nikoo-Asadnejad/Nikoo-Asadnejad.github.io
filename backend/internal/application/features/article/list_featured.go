package article

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
)

type ListFeaturedReader interface {
	Articles(context.Context, query.Filter, bool) (query.Page[Article], error)
}
type ListFeaturedHandler struct {
	Reader ListFeaturedReader
	Cache  caching.Policy
}

func (h ListFeaturedHandler) Handle(ctx context.Context, filter query.Filter) (query.Page[Article], error) {
	return query.List(ctx, h.Cache, "featured-articles", filter, func(ctx context.Context, f query.Filter) (query.Page[Article], error) {
		return h.Reader.Articles(ctx, f, true)
	})
}
