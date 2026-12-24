package skills

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Selection struct {
	ID           s.ID   `json:"id"`
	Name         string `json:"name"`
	DisplayOrder int    `json:"displayOrder"`
	SkillIDs     []s.ID `json:"skillIds"`
}
type Input struct {
	Value []Selection `json:"value"`
}
type ReplaceHandler struct{ Transaction command.Transaction }

func (h ReplaceHandler) Handle(ctx context.Context, in Input, v int64) (int64, error) {
	if in.Value == nil {
		return 0, s.Invalid("explicit value array required")
	}
	return command.MutateResume(ctx, h.Transaction, v, func(w ports.Work, x *domain.Resume) error {
		groups := []domain.SkillGroup{}
		for _, g := range in.Value {
			groups = append(groups, domain.SkillGroup{ID: g.ID, Name: g.Name, DisplayOrder: g.DisplayOrder, SkillIDs: g.SkillIDs})
			if e := command.EnsureSkills(ctx, w, g.SkillIDs); e != nil {
				return e
			}
		}
		return x.SetSkillGroups(groups)
	})
}
