package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type SkillSelection struct {
	ID           s.ID   `json:"id"`
	Name         string `json:"name"`
	DisplayOrder int    `json:"displayOrder"`
	SkillIDs     []s.ID `json:"skillIds"`
}
type References struct {
	ResumeVersion int64            `json:"resumeVersion"`
	ContactIDs    []s.ID           `json:"contactIds"`
	LinkIDs       []s.ID           `json:"linkIds"`
	SkillGroups   []SkillSelection `json:"skillGroups"`
}
type GetReferencesHandler struct{ UOW ports.UnitOfWork }

func (h GetReferencesHandler) Handle(ctx context.Context) (References, error) {
	var out References
	if e := security.Require(ctx, "resume.read"); e != nil {
		return out, e
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		r, e := w.Resumes().Get(ctx)
		if e != nil {
			return e
		}
		out = referenceDTO(r)
		return nil
	})
	return out, e
}
func referenceDTO(r *domain.Resume) References {
	out := References{ResumeVersion: r.Version, ContactIDs: append([]s.ID{}, r.ContactIDs...), LinkIDs: append([]s.ID{}, r.LinkIDs...), SkillGroups: []SkillSelection{}}
	for _, g := range r.SkillGroups {
		out.SkillGroups = append(out.SkillGroups, SkillSelection{g.ID, g.Name, g.DisplayOrder, append([]s.ID{}, g.SkillIDs...)})
	}
	return out
}
