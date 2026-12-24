package summary

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
)

type Input struct {
	Value []string `json:"value"`
}
type ReplaceHandler struct{ Transaction command.Transaction }

func (h ReplaceHandler) Handle(ctx context.Context, in Input, v int64) (int64, error) {
	return command.MutateResume(ctx, h.Transaction, v, func(w ports.Work, x *domain.Resume) error { return x.ChangeSummary(in.Value) })
}
