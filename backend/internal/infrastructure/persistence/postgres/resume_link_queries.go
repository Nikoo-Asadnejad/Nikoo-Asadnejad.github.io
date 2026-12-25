package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

func (r Reader) Links(ctx context.Context) ([]resumeview.Link, error) {
	var rows []struct {
		LinkRow
		DisplayOrder int
	}
	var parent ResumeRow
	db := r.DB.WithContext(ctx)
	if e := db.Select("id").First(&parent).Error; e != nil {
		return nil, translate(e)
	}
	e := db.Table("links AS l").Select("l.*, ref.position AS display_order").Joins("JOIN resume_link_refs ref ON ref.target_id = l.id").Where("ref.owner_id = ?", parent.ID).Order("ref.position,l.id").Scan(&rows).Error
	out := []resumeview.Link{}
	for _, m := range rows {
		out = append(out, resumeview.Link{ID: m.ID.String(), Title: m.Title, URL: m.URL, LogoURL: m.LogoURL, IconKey: m.IconKey, DisplayOrder: m.DisplayOrder})
	}
	return out, translate(e)
}
