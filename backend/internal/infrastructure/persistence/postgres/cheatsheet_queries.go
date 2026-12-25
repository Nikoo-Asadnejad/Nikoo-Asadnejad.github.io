package postgres

import (
	"context"
	cheatview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

func (r Reader) cheatDTO(db *gorm.DB, rows []CheatSheetRow, detail bool) ([]cheatview.CheatSheet, error) {
	owners := []s.ID{}
	for _, m := range rows {
		owners = append(owners, m.ID)
	}
	a, _, e := memberDTO(db, "cheat_sheet_skills", owners)
	if e != nil {
		return nil, e
	}
	out := []cheatview.CheatSheet{}
	for _, m := range rows {
		sections, count := r.Parser.Parse(m.BodyMarkdown)
		v := cheatview.CheatSheet{ID: m.ID.String(), Slug: m.Slug, Title: m.Title, ShortTitle: m.ShortTitle, Description: m.Description, RepositoryURL: m.RepositoryURL, SourceCommit: m.SourceCommit, Accent: m.Accent, DisplayOrder: m.DisplayOrder, Skills: nonnil(a[m.ID]), SectionCount: len(sections), CommandCount: count}
		if detail {
			v.Sections = nonnil(sections)
		}
		out = append(out, v)
	}
	return out, nil
}

func (r Reader) CheatSheets(ctx context.Context, f query.Filter) (query.Page[cheatview.CheatSheet], error) {
	db := r.DB.WithContext(ctx)
	rows, n, e := list[CheatSheetRow](db, f, false)
	if e != nil {
		return query.Page[cheatview.CheatSheet]{}, translate(e)
	}
	items, e := r.cheatDTO(db, rows, false)
	return query.Page[cheatview.CheatSheet]{Items: items, Page: f.Page, Limit: f.Limit, Total: n}, translate(e)
}

func (r Reader) CheatSheet(ctx context.Context, slug string) (cheatview.CheatSheet, error) {
	db := r.DB.WithContext(ctx)
	var m CheatSheetRow
	if e := db.Where("slug = ? AND status = ?", slug, s.Published).First(&m).Error; e != nil {
		return cheatview.CheatSheet{}, translate(e)
	}
	v, e := r.cheatDTO(db, []CheatSheetRow{m}, true)
	if e != nil {
		return cheatview.CheatSheet{}, translate(e)
	}
	return v[0], nil
}

var _ cheatview.ListCheatSheetsReader = Reader{}
var _ cheatview.GetCheatSheetReader = Reader{}
