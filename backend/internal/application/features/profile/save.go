package profile

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/profile"
)

type SaveHandler struct{ Transaction command.Transaction }

func (c SaveHandler) Handle(ctx context.Context, x *domain.Profile, v int64) error {
	return c.Transaction.Change(ctx, func(w ports.Work) error {
		if e := command.EnsureSkills(ctx, w, x.HighlightSkillIDs); e != nil {
			return e
		}
		if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
			return e
		}
		return command.Persist(ctx, w.Profiles(), x, v)
	})
}
