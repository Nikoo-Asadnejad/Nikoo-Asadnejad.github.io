package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

func (r Reader) Languages(ctx context.Context) ([]resumeview.Language, error) {
	rows, e := resumeRows[LanguageRow](ctx, r)
	out := []resumeview.Language{}
	for _, m := range rows {
		out = append(out, resumeview.Language{ID: m.ID.String(), Name: m.Name, Proficiency: m.Proficiency, DisplayOrder: m.DisplayOrder})
	}
	return out, translate(e)
}
