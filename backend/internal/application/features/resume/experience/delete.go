package experience

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type DeleteHandler struct{ Transaction command.Transaction }

func (h DeleteHandler) Handle(ctx context.Context, id s.ID, expected int64) (int64, error) {
	if !id.Valid() {
		return 0, s.Invalid("invalid child ID")
	}
	return command.MutateResume(ctx, h.Transaction, expected, func(_ ports.Work, r *domain.Resume) error { return r.RemoveExperience(id) })
}
