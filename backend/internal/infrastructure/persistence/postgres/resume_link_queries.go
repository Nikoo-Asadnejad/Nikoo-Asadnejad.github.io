package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

func (r Reader) Links(ctx context.Context) ([]resumeview.Link, error) {
	rows, e := resumeRows[LinkRow](ctx, r)
	out := []resumeview.Link{}
	for _, m := range rows {
		out = append(out, resumeview.Link{ID: string(m.ID), Title: m.Title, URL: m.URL, LogoURL: m.LogoURL, IconKey: m.IconKey, DisplayOrder: m.DisplayOrder})
	}
	return out, translate(e)
}
