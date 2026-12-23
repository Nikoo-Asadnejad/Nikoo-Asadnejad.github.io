package project

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
)

type GetProjectReader interface {
	Project(context.Context, string) (Project, error)
}
type GetProjectHandler struct {
	Reader GetProjectReader
	Cache  caching.Policy
}

func (h GetProjectHandler) Handle(ctx context.Context, slug string) (Project, error) {
	return query.Detail(ctx, h.Cache, "project", slug, h.Reader.Project)
}
