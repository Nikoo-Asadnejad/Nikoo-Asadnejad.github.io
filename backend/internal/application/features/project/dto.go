package project

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
)

type Project struct {
	ID                   string        `json:"id"`
	Slug                 string        `json:"slug"`
	Title                string        `json:"title"`
	Description          string        `json:"description"`
	RepositoryURL        string        `json:"repositoryUrl"`
	Skills               []skill.Skill `json:"skills"`
	Technologies         []string      `json:"technologies"`
	FeaturedTechnologies []string      `json:"featuredTechnologies,omitempty"`
	Type                 string        `json:"type"`
	Featured             bool          `json:"featured"`
	DisplayOrder         int           `json:"displayOrder"`
	FeaturedOrder        *int          `json:"featuredOrder"`
}
