package experience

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
		if !s.UniqueIDs(ids) || len(ids) != len(x.Experiences) {
			return s.Invalid("reorder requires complete unique membership")
		}
		positions := map[s.ID]int{}
		for n, id := range ids {
			positions[id] = n
		}
		for n, item := range x.Experiences {
			position, ok := positions[item.ID]
			if !ok {
				return s.Invalid("unknown reorder member")
			}
			x.Experiences[n].DisplayOrder = position
		}
		return x.Validate()
	})
}
