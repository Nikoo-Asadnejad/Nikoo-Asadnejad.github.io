package project

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
)

type ListProjectsReader interface {
	Projects(context.Context, query.Filter, bool) (query.Page[Project], error)
}
type ListProjectsHandler struct {
	Reader ListProjectsReader
	Cache  caching.Policy
}

func (h ListProjectsHandler) Handle(ctx context.Context, filter query.Filter) (query.Page[Project], error) {
	return query.List(ctx, h.Cache, "projects", filter, func(ctx context.Context, f query.Filter) (query.Page[Project], error) {
		return h.Reader.Projects(ctx, f, false)
	})
}
