package admin

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/skill"
)

type Fields struct {
	Name    string        `json:"name"`
	IconKey string        `json:"iconKey"`
	Level   *domain.Level `json:"level"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func FromEntity(x *domain.Skill) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Name: x.Name, IconKey: x.IconKey, Level: x.Level}}
}
func (x Fields) entity(root s.Root) *domain.Skill {
	return &domain.Skill{Root: root, Name: x.Name, IconKey: x.IconKey, Level: x.Level}
}
