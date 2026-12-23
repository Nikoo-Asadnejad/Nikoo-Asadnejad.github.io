package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type Language struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Proficiency  string `json:"proficiency"`
	DisplayOrder int    `json:"displayOrder"`
}
type GetLanguagesReader interface {
	Languages(context.Context) ([]Language, error)
}
type GetLanguagesHandler struct {
	Reader GetLanguagesReader
	Cache  caching.Policy
}

func (h GetLanguagesHandler) Handle(ctx context.Context) ([]Language, error) {
	return caching.Read(ctx, h.Cache, "languages", false, h.Reader.Languages)
}
