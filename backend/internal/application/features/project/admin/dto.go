package admin

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/project"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Slug             string        `json:"slug"`
	Title            string        `json:"title"`
	RepositoryURL    string        `json:"repositoryUrl"`
	Description      string        `json:"description"`
	SkillIDs         []s.ID        `json:"skillIds"`
	FeaturedSkillIDs []s.ID        `json:"featuredSkillIds"`
	Type             s.ContentType `json:"type"`
	Status           s.Status      `json:"status"`
	DisplayOrder     int           `json:"displayOrder"`
	FeaturedOrder    *int          `json:"featuredOrder"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func FromEntity(x *domain.Project) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Slug: x.Slug, Title: x.Title, RepositoryURL: x.RepositoryURL, Description: x.Description, SkillIDs: x.SkillIDs, FeaturedSkillIDs: x.FeaturedSkillIDs, Type: x.Type, Status: x.Status, DisplayOrder: x.DisplayOrder, FeaturedOrder: x.FeaturedOrder}}
}
func (x Fields) entity(root s.Root) *domain.Project {
	return &domain.Project{Root: root, Slug: x.Slug, Title: x.Title, RepositoryURL: x.RepositoryURL, Description: x.Description, SkillIDs: x.SkillIDs, FeaturedSkillIDs: x.FeaturedSkillIDs, Type: x.Type, Status: x.Status, Ordering: s.Ordering{DisplayOrder: x.DisplayOrder, FeaturedOrder: x.FeaturedOrder}}
}
