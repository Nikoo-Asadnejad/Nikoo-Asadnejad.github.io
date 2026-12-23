package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type Link struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	URL          string `json:"url"`
	LogoURL      string `json:"logoUrl,omitempty"`
	IconKey      string `json:"iconKey,omitempty"`
	DisplayOrder int    `json:"displayOrder"`
}
type GetLinksReader interface {
	Links(context.Context) ([]Link, error)
}
type GetLinksHandler struct {
	Reader GetLinksReader
	Cache  caching.Policy
}

func (h GetLinksHandler) Handle(ctx context.Context) ([]Link, error) {
	return caching.Read(ctx, h.Cache, "links", false, h.Reader.Links)
}
