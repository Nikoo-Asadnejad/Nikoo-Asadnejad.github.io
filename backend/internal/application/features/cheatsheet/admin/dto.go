package admin

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/cheatsheet"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Slug          string   `json:"slug"`
	Title         string   `json:"title"`
	ShortTitle    string   `json:"shortTitle"`
	Description   string   `json:"description"`
	RepositoryURL string   `json:"repositoryUrl"`
	SourceCommit  string   `json:"sourceCommit"`
	BodyMarkdown  string   `json:"bodyMarkdown"`
	Accent        string   `json:"accent"`
	SkillIDs      []s.ID   `json:"skillIds"`
	DisplayOrder  int      `json:"displayOrder"`
	Status        s.Status `json:"status"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func FromEntity(x *domain.CheatSheet) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Slug: x.Slug, Title: x.Title, ShortTitle: x.ShortTitle, Description: x.Description, RepositoryURL: x.RepositoryURL, SourceCommit: x.SourceCommit, BodyMarkdown: x.BodyMarkdown, Accent: x.Accent, SkillIDs: x.SkillIDs, DisplayOrder: x.DisplayOrder, Status: x.Status}}
}
func (x Fields) entity(root s.Root) *domain.CheatSheet {
	return &domain.CheatSheet{Root: root, Slug: x.Slug, Title: x.Title, ShortTitle: x.ShortTitle, Description: x.Description, RepositoryURL: x.RepositoryURL, SourceCommit: x.SourceCommit, BodyMarkdown: x.BodyMarkdown, Accent: x.Accent, SkillIDs: x.SkillIDs, DisplayOrder: x.DisplayOrder, Status: x.Status}
}
