package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PatchSkillsCommand struct {
	GroupID s.ID   `json:"groupId"`
	Add     []s.ID `json:"add"`
	Remove  []s.ID `json:"remove"`
}
type PatchSkillsHandler struct{ Transaction command.Transaction }

func (h PatchSkillsHandler) Handle(ctx context.Context, input PatchSkillsCommand, expected int64) (int64, error) {
	return command.MutateResume(ctx, h.Transaction, expected, func(w ports.Work, r *domain.Resume) error {
		if len(input.Add) == 0 && len(input.Remove) == 0 {
			return s.Invalid("at least one add or remove required")
		}
		if _, e := s.PatchReferences(nil, input.Add, input.Remove); e != nil {
			return e
		}
		if e := command.EnsureSkills(ctx, w, input.Add); e != nil {
			return e
		}
		return r.PatchSkills(input.GroupID, input.Add, input.Remove)
	})
}
