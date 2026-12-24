package group

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type PatchHandler struct{ Transaction command.Transaction }

func (h PatchHandler) Handle(ctx context.Context, id s.ID, patch map[string]json.RawMessage, v int64) (Result, error) {
	if !id.Valid() {
		return Result{}, s.Invalid("invalid group ID")
	}
	var out Result
	version, e := command.MutateResume(ctx, h.Transaction, v, func(w ports.Work, x *domain.Resume) error {
		var current *domain.SkillGroup
		for _, g := range x.SkillGroups {
			if g.ID == id {
				copy := g
				current = &copy
				break
			}
		}
		if current == nil {
			return s.ErrNotFound
		}
		in, e := command.MergeFields(FromEntity(*current).Fields, patch)
		if e != nil {
			return e
		}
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
