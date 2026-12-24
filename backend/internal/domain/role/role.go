package role

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Role struct {
	Description string
	s.Root
	Name            string
	PermissionCodes []string
	IsSystem        bool
}

func (x Role) Validate() error {
	if e := x.Root.Validate(); e != nil {
		return e
	}
	if !s.Required(x.Name, 80) {
		return s.Invalid("invalid role")
	}
	seen := map[string]bool{}
	for _, p := range x.PermissionCodes {
		if p == "" || seen[p] {
			return s.Invalid("invalid permission")
		}
		seen[p] = true
	}
	return nil
}

type Repository interface {
	GetByID(context.Context, s.ID) (*Role, error)
	Add(context.Context, *Role) error
	Save(context.Context, *Role, int64) error
	Delete(context.Context, s.ID, int64) error
}
