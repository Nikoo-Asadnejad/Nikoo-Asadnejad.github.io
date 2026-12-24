package contact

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
	if e := security.Require(ctx, "contacts.update"); e != nil {
		return out, e
	}
	if !id.Valid() {
		return out, s.Invalid("invalid ID")
	}
	e := h.Transaction.Change(ctx, func(w ports.Work) error {
		x, e := w.Contacts().GetByID(ctx, id)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		fields, e := command.MergeFields(dto(x).Fields, patch)
		if e != nil {
			return e
		}
		x = fields.entity(x.Root)
		if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
			return e
		}
		if e = w.Contacts().Save(ctx, x, expected); e != nil {
			return e
		}
		x.Version = expected + 1
		out = dto(x)
		return nil
	})
	return out, e
}
