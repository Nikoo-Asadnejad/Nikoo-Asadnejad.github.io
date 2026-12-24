package group

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type DeleteHandler struct{ Transaction command.Transaction }

func (h DeleteHandler) Handle(ctx context.Context, id s.ID, v int64) (Result, error) {
	if !id.Valid() {
		return Result{}, s.Invalid("invalid group ID")
	}
	var out Result
	version, e := command.MutateResume(ctx, h.Transaction, v, func(w ports.Work, x *domain.Resume) error { return x.RemoveSkillGroup(id) })
	out.ResumeVersion = version
	return out, e
}
