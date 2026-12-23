package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type GetProfileReader interface {
	GetProfile(context.Context) (Profile, error)
}
type GetProfileHandler struct {
	Reader GetProfileReader
	Cache  caching.Policy
}

func (h GetProfileHandler) Handle(ctx context.Context) (Profile, error) {
	return caching.Read(ctx, h.Cache, "profile", false, h.Reader.GetProfile)
}
