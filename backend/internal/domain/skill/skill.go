package skill

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
)

type Level string

const (
	Foundational Level = "Foundational"
	Intermediate Level = "Intermediate"
	Advanced     Level = "Advanced"
	Expert       Level = "Expert"
)

type Skill struct {
	s.Root
	Name, IconKey string
	Level         *Level
}

func Normalize(name string) string { return strings.ToLower(strings.Join(strings.Fields(name), " ")) }
func (a Skill) Validate() error {
	if e := a.Root.Validate(); e != nil {
		return e
	}
	if !s.Required(a.Name, 160) || (a.Level != nil && *a.Level != Foundational && *a.Level != Intermediate && *a.Level != Advanced && *a.Level != Expert) {
		return s.Invalid("invalid skill")
	}
	return nil
}

type Repository interface {
	GetByID(context.Context, s.ID) (*Skill, error)
	Add(context.Context, *Skill) error
	Save(context.Context, *Skill, int64) error
	Delete(context.Context, s.ID, int64) error
}
