package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type CV struct {
	DocumentURL string `json:"documentUrl"`
	PreviewURL  string `json:"previewUrl"`
}
type GetCVReader interface {
	CV(context.Context) (CV, error)
}
type GetCVHandler struct {
	Reader GetCVReader
	Cache  caching.Policy
}

func (h GetCVHandler) Handle(ctx context.Context) (CV, error) {
	return caching.Read(ctx, h.Cache, "cv", false, h.Reader.CV)
}
