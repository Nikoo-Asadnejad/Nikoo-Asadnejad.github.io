package cheatsheet

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/cheatsheet"
)

type SaveHandler struct{ Transaction command.Transaction }

func (c SaveHandler) Handle(ctx context.Context, x *domain.CheatSheet, v int64) error {
	return c.Transaction.Change(ctx, func(w ports.Work) error {
		if e := command.EnsureSkills(ctx, w, x.SkillIDs); e != nil {
			return e
		}
		return command.Persist(ctx, w.CheatSheets(), x, v)
	})
}
