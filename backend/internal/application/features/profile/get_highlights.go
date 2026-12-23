package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
)

type GetHighlightsReader interface {
	Highlights(context.Context) ([]skill.Skill, error)
}
type GetHighlightsHandler struct {
	Reader GetHighlightsReader
	Cache  caching.Policy
}

func (h GetHighlightsHandler) Handle(ctx context.Context) ([]skill.Skill, error) {
	return caching.Read(ctx, h.Cache, "profile-highlights", false, h.Reader.Highlights)
}
