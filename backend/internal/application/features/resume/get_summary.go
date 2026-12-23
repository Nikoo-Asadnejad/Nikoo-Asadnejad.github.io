package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type GetSummaryReader interface {
	Summary(context.Context) ([]string, error)
}
type GetSummaryHandler struct {
	Reader GetSummaryReader
	Cache  caching.Policy
}

func (h GetSummaryHandler) Handle(ctx context.Context) ([]string, error) {
	return caching.Read(ctx, h.Cache, "summary", false, h.Reader.Summary)
}
