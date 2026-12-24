package experience

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PatchHandler struct{ Transaction command.Transaction }

func (h PatchHandler) Handle(ctx context.Context, id s.ID, patch map[string]json.RawMessage, expected int64) (Result, error) {
	var out Result
	if !id.Valid() {
		return out, s.Invalid("invalid child ID")
	}
	v, e := command.MutateResume(ctx, h.Transaction, expected, func(_ ports.Work, r *domain.Resume) error {
		for _, x := range r.Experiences {
			if x.ID == id {
				fields, e := command.MergeFields(dto(x).Fields, patch)
				if e != nil {
					return e
				}
				updated := fields.entity(id)
				if e = r.UpdateExperience(updated); e != nil {
					return e
				}
				out.Item = dto(updated)
				return nil
			}
		}
		return s.ErrNotFound
	})
	out.ResumeVersion = v
	return out, e
}
