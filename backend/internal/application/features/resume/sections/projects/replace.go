package projects

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Input struct {
	Value []s.ID `json:"value"`
}
type ReplaceHandler struct{ Transaction command.Transaction }

func (h ReplaceHandler) Handle(ctx context.Context, in Input, v int64) (int64, error) {
	if in.Value == nil {
		return 0, s.Invalid("explicit value array required")
	}
	return command.MutateResume(ctx, h.Transaction, v, func(w ports.Work, x *domain.Resume) error {
		if e := command.EnsureProjects(ctx, w, in.Value); e != nil {
			return e
		}
		return x.SetProjects(in.Value)
	})
}
