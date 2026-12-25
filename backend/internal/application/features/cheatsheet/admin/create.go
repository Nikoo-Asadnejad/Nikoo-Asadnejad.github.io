package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type CreateHandler struct{ Transaction command.Transaction }

func (h CreateHandler) Handle(ctx context.Context, input Fields) (Item, error) {
	var out Item
	if e := security.Require(ctx, "cheat_sheets.create"); e != nil {
		return out, e
	}
	publicChanged := false
	e := h.Transaction.ChangeIf(ctx, func(w ports.Work) error {
		id, e := w.NextID(ctx)
		if e != nil {
			return e
		}
		x := input.entity(s.NewRoot(id))
		if x.Status == "" {
			x.Status = s.Draft
		}
		if x.Status != s.Draft {
			if e := security.Require(ctx, "cheat_sheets.publish"); e != nil {
				return e
			}
		}
		if e := command.EnsureSkills(ctx, w, x.SkillIDs); e != nil {
			return e
		}
		if e := w.CheatSheets().Add(ctx, x); e != nil {
			return e
		}
		publicChanged = x.Status == s.Published
		out = FromEntity(x)
		return nil
	}, func() bool { return publicChanged })
	return out, e
}
