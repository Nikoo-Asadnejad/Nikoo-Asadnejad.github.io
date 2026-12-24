package admin

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PatchHandler struct{ Transaction command.Transaction }

func (h PatchHandler) Handle(ctx context.Context, id s.ID, patch map[string]json.RawMessage, expected int64) (Item, error) {
	var out Item
	if e := security.Require(ctx, "profile.update"); e != nil {
		return out, e
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		if !id.Valid() {
			return s.Invalid("invalid ID")
		}
		x, e := w.Profiles().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		input, e := command.MergeFields(FromEntity(x).Fields, patch)
		if e != nil {
			return e
		}
		next := input.entity(x.Root)
		x = next
		if e := command.EnsureSkills(ctx, w, x.HighlightSkillIDs); e != nil {
			return e
		}
		if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
			return e
		}
		if e := w.Profiles().Save(ctx, x, expected); e != nil {
			return e
		}
		x.Version = expected + 1
		out = FromEntity(x)
		return nil
	})
	return out, e
}
