package group

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type ListHandler struct{ UOW ports.UnitOfWork }

func (h ListHandler) Handle(ctx context.Context) (ListResult, error) {
	out := ListResult{Items: []Item{}}
	if e := security.Require(ctx, "resume.read"); e != nil {
		return out, e
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Resumes().Get(ctx)
		if e != nil {
			return e
		}
		out.ResumeVersion = x.Version
		for _, g := range x.SkillGroups {
			out.Items = append(out.Items, FromEntity(g))
		}
		return nil
	})
	return out, e
}
