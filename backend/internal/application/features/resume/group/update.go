package group

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type UpdateHandler struct{ Transaction command.Transaction }

func (h UpdateHandler) Handle(ctx context.Context, id s.ID, in Fields, v int64) (Result, error) {
	if !id.Valid() {
		return Result{}, s.Invalid("invalid group ID")
	}
	var out Result
	version, e := command.MutateResume(ctx, h.Transaction, v, func(w ports.Work, x *domain.Resume) error {
		if e := command.EnsureSkills(ctx, w, in.SkillIDs); e != nil {
			return e
		}
		item := in.entity(id)
		if e := x.UpdateSkillGroup(item); e != nil {
			return e
		}
		out.Item = FromEntity(item)
		return nil
	})
	out.ResumeVersion = version
	return out, e
}
