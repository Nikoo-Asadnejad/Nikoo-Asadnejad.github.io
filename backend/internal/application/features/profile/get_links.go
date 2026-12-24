package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

type GetLinksReader interface {
	ProfileLinks(context.Context) ([]resumeview.Link, error)
}
type GetLinksHandler struct {
	Reader GetLinksReader
	Cache  caching.Policy
}

func (h GetLinksHandler) Handle(ctx context.Context) ([]resumeview.Link, error) {
	return caching.Read(ctx, h.Cache, "profile-links", false, h.Reader.ProfileLinks)
}
