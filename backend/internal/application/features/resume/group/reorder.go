package group

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type ReorderHandler struct{ Transaction command.Transaction }

func (h ReorderHandler) Handle(ctx context.Context, ids []s.ID, v int64) (int64, error) {
	return command.MutateResume(ctx, h.Transaction, v, func(_ ports.Work, x *domain.Resume) error {
		if len(ids) != len(x.SkillGroups) || !s.UniqueIDs(ids) {
			return s.Invalid("complete unique group IDs required")
		}
		positions := map[s.ID]int{}
		for n, id := range ids {
			positions[id] = n
		}
		for n, g := range x.SkillGroups {
			p, ok := positions[g.ID]
			if !ok {
				return s.Invalid("unknown group")
			}
			x.SkillGroups[n].DisplayOrder = p
		}
		return x.Validate()
	})
}
