package experience

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type UpdateHandler struct{ Transaction command.Transaction }

func (h UpdateHandler) Handle(ctx context.Context, id s.ID, input Fields, expected int64) (Result, error) {
	if !id.Valid() {
		return Result{}, s.Invalid("invalid child ID")
	}
	x := input.entity(id)
	v, e := command.MutateResume(ctx, h.Transaction, expected, func(_ ports.Work, r *domain.Resume) error { return r.UpdateExperience(x) })
	return Result{ResumeVersion: v, Item: dto(x)}, e
}
