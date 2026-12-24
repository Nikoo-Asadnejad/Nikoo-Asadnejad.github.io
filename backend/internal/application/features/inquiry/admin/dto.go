package admin

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/inquiry"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Name    string        `json:"name"`
	Email   string        `json:"email"`
	Subject string        `json:"subject"`
	Message string        `json:"message"`
	Status  domain.Status `json:"status"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func FromEntity(x *domain.Inquiry) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Name: x.Name, Email: x.Email, Subject: x.Subject, Message: x.Message, Status: x.Status}}
}
func (x Fields) entity(root s.Root) *domain.Inquiry {
	return &domain.Inquiry{Root: root, Name: x.Name, Email: x.Email, Subject: x.Subject, Message: x.Message, Status: x.Status}
}
