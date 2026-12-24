package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type UpdateHandler struct{ Transaction command.Transaction }

func (h UpdateHandler) Handle(ctx context.Context, id s.ID, input Fields, expected int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "cheat_sheets.update"); e != nil {
		return out, e
	}
	publicChanged := false
	e := h.Transaction.ChangeIf(ctx, func(w ports.Work) error {
		if !id.Valid() {
			return s.Invalid("invalid ID")
		}
		x, e := w.CheatSheets().GetByID(ctx, id)
		if e != nil {
			return e
		}
		publicChanged = x.Status == s.Published
		if x.Version != expected {
			return s.ErrConflict
		}
		next := input.entity(x.Root)
		if next.Status != x.Status {
			if e := security.Require(ctx, "cheat_sheets.publish"); e != nil {
				return e
			}
		}
		x = next
		if e := command.EnsureSkills(ctx, w, x.SkillIDs); e != nil {
			return e
		}
		if e := w.CheatSheets().Save(ctx, x, expected); e != nil {
			return e
		}
		x.Version = expected + 1
		publicChanged = publicChanged || x.Status == s.Published
		out = FromEntity(x)
		return nil
	}, func() bool { return publicChanged })
	return out, e
}
