package profile

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/mail"
)

type Profile struct {
	s.Root
	Name, LocalizedName, Title, Summary string
	Image                               s.ImageReference
	Email, Phone, Location              string
	HighlightSkillIDs                   []s.ID
}

func (p Profile) Validate() error {
	if e := p.Root.Validate(); e != nil {
		return e
	}
	if !s.Required(p.Name, 160) || !s.Required(p.Title, 160) || !s.Required(p.Summary, 10000) || !p.Image.Valid(false) || !s.UniqueIDs(p.HighlightSkillIDs) {
		return s.Invalid("invalid profile")
	}
	if p.Email != "" {
		a, e := mail.ParseAddress(p.Email)
		if e != nil || a.Address != p.Email {
			return s.Invalid("invalid email")
		}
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
	GetByID(context.Context, s.ID) (*Profile, error)
	Add(context.Context, *Profile) error
	Save(context.Context, *Profile, int64) error
	Delete(context.Context, s.ID, int64) error
}
