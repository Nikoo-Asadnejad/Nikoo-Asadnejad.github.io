package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
)

type SaveHandler struct{ Transaction command.Transaction }

func (c SaveHandler) Handle(ctx context.Context, x *domain.Resume, v int64) error {
	return c.Transaction.Change(ctx, func(w ports.Work) error {
		if e := command.EnsureSkills(ctx, w, x.SkillIDs()); e != nil {
			return e
		}
		if e := command.EnsureProjects(ctx, w, x.ProjectIDs); e != nil {
			return e
		}
		if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
			return e
		}
		if e := command.EnsureContacts(ctx, w, x.ContactIDs); e != nil {
			return e
		}
		return command.Persist(ctx, w.Resumes(), x, v)
	})
}
