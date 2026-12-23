package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
)

type GetImageReader interface {
	GetProfileImage(context.Context) (readmodel.Image, error)
}
type GetImageHandler struct {
	Reader GetImageReader
	Cache  caching.Policy
}

func (h GetImageHandler) Handle(ctx context.Context) (readmodel.Image, error) {
	return caching.Read(ctx, h.Cache, "profile-image", false, h.Reader.GetProfileImage)
}
