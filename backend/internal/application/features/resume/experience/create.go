package experience

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
)

type CreateHandler struct{ Transaction command.Transaction }

func (h CreateHandler) Handle(ctx context.Context, input Fields, expected int64) (Result, error) {
	var x domain.Experience
	v, e := command.MutateResume(ctx, h.Transaction, expected, func(w ports.Work, r *domain.Resume) error {
		id, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		x = input.entity(id)
		return r.AddExperience(x)
	})
	return Result{ResumeVersion: v, Item: dto(x)}, e
}
