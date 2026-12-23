package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/project"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type ProjectRow struct {
	Base
	Slug          string
	Title         string
	RepositoryURL string
	Description   string
	Type          s.ContentType
	Status        s.Status
	DisplayOrder  int
	FeaturedOrder *int
}

func (ProjectRow) TableName() string { return "projects" }

func toProject(x *project.Project) ProjectRow {
	return ProjectRow{Base: base(x.Root), Slug: x.Slug, Title: x.Title, RepositoryURL: x.RepositoryURL, Description: x.Description, Type: x.Type, Status: x.Status, DisplayOrder: x.DisplayOrder, FeaturedOrder: x.FeaturedOrder}
}

func fromProject(m ProjectRow) *project.Project {
	return &project.Project{Root: root(m.Base), Ordering: s.Ordering{DisplayOrder: m.DisplayOrder, FeaturedOrder: m.FeaturedOrder}, Slug: m.Slug, Title: m.Title, RepositoryURL: m.RepositoryURL, Description: m.Description, Type: m.Type, Status: m.Status}
}

func (w Work) Projects() project.Repository {
	return repository[project.Project, ProjectRow]{w.DB, toProject, fromProject, func(x *project.Project) error { return x.Validate() }, func(db *gorm.DB, x *project.Project, id s.ID) error {
		m, e := getMembers(db, "project_skills", id)
		x.SkillIDs = ids(m)
		x.FeaturedSkillIDs = featured(m)
		return e
	}, func(db *gorm.DB, x *project.Project, id s.ID) error {
		return setMembers(db, "project_skills", id, x.SkillIDs, x.FeaturedSkillIDs)
	}, func(x *project.Project) s.ID { return x.ID }}
}
