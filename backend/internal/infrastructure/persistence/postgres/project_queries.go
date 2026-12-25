package postgres

import (
	"context"
	projectview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

func projectDTO(db *gorm.DB, rows []ProjectRow) ([]projectview.Project, error) {
	owners := []s.ID{}
	for _, m := range rows {
		owners = append(owners, m.ID)
	}
	a, b, e := memberDTO(db, "project_skills", owners)
	if e != nil {
		return nil, e
	}
	out := []projectview.Project{}
	for _, m := range rows {
		out = append(out, projectview.Project{ID: m.ID.String(), Slug: m.Slug, Title: m.Title, Description: m.Description, RepositoryURL: m.RepositoryURL, Skills: nonnil(a[m.ID]), Technologies: names(a[m.ID]), FeaturedTechnologies: nonnil(b[m.ID]), Type: string(m.Type), Featured: m.Type == s.Featured, DisplayOrder: m.DisplayOrder, FeaturedOrder: m.FeaturedOrder})
	}
	return out, nil
}

func (r Reader) Projects(ctx context.Context, f query.Filter, featured bool) (query.Page[projectview.Project], error) {
	db := r.DB.WithContext(ctx)
	rows, n, e := list[ProjectRow](db, f, featured)
	if e != nil {
		return query.Page[projectview.Project]{}, translate(e)
	}
	items, e := projectDTO(db, rows)
	return query.Page[projectview.Project]{Items: items, Page: f.Page, Limit: f.Limit, Total: n}, translate(e)
}

func (r Reader) Project(ctx context.Context, slug string) (projectview.Project, error) {
	db := r.DB.WithContext(ctx)
	var m ProjectRow
	if e := db.Where("slug = ? AND status = ?", slug, s.Published).First(&m).Error; e != nil {
		return projectview.Project{}, translate(e)
	}
	v, e := projectDTO(db, []ProjectRow{m})
	if e != nil {
		return projectview.Project{}, translate(e)
	}
	return v[0], nil
}

var _ projectview.ListProjectsReader = Reader{}
var _ projectview.ListFeaturedReader = Reader{}
var _ projectview.GetProjectReader = Reader{}
