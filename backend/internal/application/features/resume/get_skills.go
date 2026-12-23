package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
)

type SkillGroup struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Skills       []string      `json:"skills"`
	SkillDetails []skill.Skill `json:"skillDetails"`
	DisplayOrder int           `json:"displayOrder"`
}
type GetSkillsReader interface {
	Skills(context.Context) ([]SkillGroup, error)
}
type GetSkillsHandler struct {
	Reader GetSkillsReader
	Cache  caching.Policy
}

func (h GetSkillsHandler) Handle(ctx context.Context) ([]SkillGroup, error) {
	return caching.Read(ctx, h.Cache, "skills", false, h.Reader.Skills)
}
