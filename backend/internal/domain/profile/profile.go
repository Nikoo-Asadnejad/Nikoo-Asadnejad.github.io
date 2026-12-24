package profile

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Profile struct {
	s.Root
	Name, LocalizedName, Title, Summary string
	Image                               s.ImageReference
	Location                            string
	LinkIDs                             []s.ID
	HighlightSkillIDs                   []s.ID
}

func (p Profile) Validate() error {
	if e := p.Root.Validate(); e != nil {
		return e
	}
	if !s.Required(p.Name, 160) || !s.Required(p.Title, 160) || !s.Required(p.Summary, 10000) || !p.Image.Valid(true) || !s.UniqueIDs(p.HighlightSkillIDs) || !s.UniqueIDs(p.LinkIDs) {
		return s.Invalid("invalid profile")
	}
	return nil
}
func (p *Profile) SetHighlights(ids []s.ID) error {
	if !s.UniqueIDs(ids) {
		return s.Invalid("duplicate or invalid skills")
	}
	p.HighlightSkillIDs = append([]s.ID{}, ids...)
	return nil
}

type Repository interface {
	Get(context.Context) (*Profile, error)
	GetByID(context.Context, s.ID) (*Profile, error)
	Add(context.Context, *Profile) error
	Save(context.Context, *Profile, int64) error
	Delete(context.Context, s.ID, int64) error
}
