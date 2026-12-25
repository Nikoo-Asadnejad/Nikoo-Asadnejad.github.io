package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) Skills(ctx context.Context) ([]resumeview.SkillGroup, error) {
	rows, e := resumeRows[SkillGroupRow](ctx, r)
	if e != nil {
		return nil, translate(e)
	}
	owners := []s.ID{}
	for _, m := range rows {
		owners = append(owners, m.ID)
	}
	a, _, e := memberDTO(r.DB.WithContext(ctx), "resume_skill_group_skills", owners)
	if e != nil {
		return nil, translate(e)
	}
	out := []resumeview.SkillGroup{}
	for _, m := range rows {
		out = append(out, resumeview.SkillGroup{ID: m.ID.String(), Title: m.Name, Skills: names(a[m.ID]), SkillDetails: nonnil(a[m.ID]), DisplayOrder: m.DisplayOrder})
	}
	return out, nil
}
