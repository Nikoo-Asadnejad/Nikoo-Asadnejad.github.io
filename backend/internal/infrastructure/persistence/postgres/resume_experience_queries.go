package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

func (r Reader) Experiences(ctx context.Context) ([]resumeview.Experience, error) {
	rows, e := resumeRows[ExperienceRow](ctx, r)
	out := []resumeview.Experience{}
	for _, m := range rows {
		out = append(out, resumeview.Experience{ID: m.ID.String(), StartDate: string(m.StartDate), EndDate: datePtr(m.EndDate), Company: m.CompanyName, CompanyLogo: m.CompanyLogoURL, CompanyURL: m.CompanyURL, CompanySummary: m.CompanyDescription, Role: m.JobTitle, Period: period(m.StartDate, m.EndDate), Duration: duration(m.StartDate, m.EndDate), Achievements: nonnil(m.Achievements.ValueData), DisplayOrder: m.DisplayOrder})
	}
	return out, translate(e)
}
