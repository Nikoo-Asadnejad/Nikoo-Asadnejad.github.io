package role

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/role"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
	PermissionCodes []string `json:"permissionCodes"`
	IsSystem        bool     `json:"isSystem"`
}
type CreateCommand struct {
	Fields
	PermissionCodes []string `json:"permissionCodes"`
}
type PermissionSelection struct {
	PermissionCodes []string `json:"permissionCodes"`
}

func FromEntity(r *domain.Role) Item {
	return Item{ID: r.ID, Version: r.Version, Fields: Fields{Name: r.Name, Description: r.Description}, PermissionCodes: append([]string{}, r.PermissionCodes...), IsSystem: r.IsSystem}
}
