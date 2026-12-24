package contact

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	LinkIDs []s.ID `json:"linkIds"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func dto(x *domain.Contact) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Email: x.Email, Phone: x.Phone, LinkIDs: append([]s.ID{}, x.LinkIDs...)}}
}
func (x Fields) entity(root s.Root) *domain.Contact {
	return &domain.Contact{Root: root, Email: x.Email, Phone: x.Phone, LinkIDs: x.LinkIDs}
}
