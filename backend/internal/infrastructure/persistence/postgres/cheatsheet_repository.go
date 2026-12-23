package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/cheatsheet"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type CheatSheetRow struct {
	Base
	Slug          string
	Title         string
	ShortTitle    string
	Description   string
	RepositoryURL string
	SourceCommit  string
	BodyMarkdown  string
	Accent        string
	DisplayOrder  int
	Status        s.Status
}

func (CheatSheetRow) TableName() string { return "cheat_sheets" }

func toCheatSheet(x *cheatsheet.CheatSheet) CheatSheetRow {
	return CheatSheetRow{Base: base(x.Root), Slug: x.Slug, Title: x.Title, ShortTitle: x.ShortTitle, Description: x.Description, RepositoryURL: x.RepositoryURL, SourceCommit: x.SourceCommit, BodyMarkdown: x.BodyMarkdown, Accent: x.Accent, DisplayOrder: x.DisplayOrder, Status: x.Status}
}

func fromCheatSheet(m CheatSheetRow) *cheatsheet.CheatSheet {
	return &cheatsheet.CheatSheet{Root: root(m.Base), Slug: m.Slug, Title: m.Title, ShortTitle: m.ShortTitle, Description: m.Description, RepositoryURL: m.RepositoryURL, SourceCommit: m.SourceCommit, BodyMarkdown: m.BodyMarkdown, Accent: m.Accent, DisplayOrder: m.DisplayOrder, Status: m.Status}
}

func (w Work) CheatSheets() cheatsheet.Repository {
	return repository[cheatsheet.CheatSheet, CheatSheetRow]{w.DB, toCheatSheet, fromCheatSheet, func(x *cheatsheet.CheatSheet) error { return x.Validate() }, func(db *gorm.DB, x *cheatsheet.CheatSheet, id s.ID) error {
		m, e := getMembers(db, "cheat_sheet_skills", id)
		x.SkillIDs = ids(m)
		return e
	}, func(db *gorm.DB, x *cheatsheet.CheatSheet, id s.ID) error {
		return setMembers(db, "cheat_sheet_skills", id, x.SkillIDs, nil)
	}, func(x *cheatsheet.CheatSheet) s.ID { return x.ID }}
}
