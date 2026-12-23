package project

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Project struct {
	s.Root
	s.Ordering
	Slug, Title, RepositoryURL, Description string
	SkillIDs, FeaturedSkillIDs              []s.ID
	Type                                    s.ContentType
	Status                                  s.Status
}

func (p Project) Validate() error {
	if e := p.Root.Validate(); e != nil {
		return e
	}
	if !s.ValidSlug(p.Slug) || !s.Required(p.Title, 300) || !s.Required(p.Description, 20000) || !s.URL(p.RepositoryURL, false, false) || !s.UniqueIDs(p.SkillIDs) || !s.Subset(p.FeaturedSkillIDs, p.SkillIDs) || !p.Type.Valid() || !p.Status.Valid() || !p.Ordering.Valid() {
		return s.Invalid("invalid project")
	}
	return nil
}
func (p *Project) SetSkills(ids, featured []s.ID) error {
	if !s.UniqueIDs(ids) || !s.Subset(featured, ids) {
		return s.Invalid("invalid skill selection")
	}
	p.SkillIDs = append([]s.ID{}, ids...)
	p.FeaturedSkillIDs = append([]s.ID{}, featured...)
	return nil
}
func (p *Project) Feature(v bool) {
	p.Type = s.Normal
	if v {
		p.Type = s.Featured
	}
}
func (p *Project) Publish() error {
	q := *p
	q.Status = s.Published
	if err := q.Validate(); err != nil {
		return err
	}
	*p = q
	return nil
}
func (p *Project) Archive() { p.Status = s.Archived }

type Repository interface {
	GetByID(context.Context, s.ID) (*Project, error)
	Add(context.Context, *Project) error
	Save(context.Context, *Project, int64) error
	Delete(context.Context, s.ID, int64) error
}
