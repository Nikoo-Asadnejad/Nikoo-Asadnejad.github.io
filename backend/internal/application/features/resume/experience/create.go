package experience

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type CreateHandler struct{ Transaction command.Transaction }

func (h CreateHandler) Handle(ctx context.Context, input Fields, expected int64) (Result, error) {
	id := s.NewID()
	x := input.entity(id)
	v, e := command.MutateResume(ctx, h.Transaction, expected, func(_ ports.Work, r *domain.Resume) error { return r.AddExperience(x) })
	return Result{ResumeVersion: v, Item: dto(x)}, e
}
