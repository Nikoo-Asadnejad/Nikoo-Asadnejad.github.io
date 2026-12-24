package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/link"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) ListLinks(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	db := r.DB.WithContext(ctx).Model(&LinkRow{})
	if f.Search != "" {
		return out, s.Invalid("search is not supported on this resource")
	}
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	var rows []LinkRow
	if e := db.Order("id").Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	for _, x := range rows {
		out.Items = append(out.Items, view.Item{ID: x.ID, Version: x.Version, Fields: view.Fields{Title: x.Title, URL: x.URL, LogoURL: x.LogoURL, IconKey: x.IconKey}})
	}
	return out, nil
}
