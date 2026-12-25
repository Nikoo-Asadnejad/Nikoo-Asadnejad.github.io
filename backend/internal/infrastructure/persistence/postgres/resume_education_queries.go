package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

func (r Reader) Education(ctx context.Context) ([]resumeview.Education, error) {
	rows, e := resumeRows[EducationRow](ctx, r)
	out := []resumeview.Education{}
	for _, m := range rows {
		out = append(out, resumeview.Education{ID: m.ID.String(), StartDate: string(m.StartDate), EndDate: datePtr(m.EndDate), Institution: m.InstitutionName, FieldOfStudy: m.FieldOfStudy, DegreeLevel: m.DegreeLevel, Degree: m.DegreeLevel + " of " + m.FieldOfStudy, Period: period(m.StartDate, m.EndDate), DisplayOrder: m.DisplayOrder})
	}
	return out, translate(e)
}
