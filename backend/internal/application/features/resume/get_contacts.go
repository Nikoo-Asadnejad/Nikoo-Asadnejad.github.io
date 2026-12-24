package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type Contact struct {
	ID    string `json:"id"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
	Links []Link `json:"links"`
}
type GetContactsReader interface {
	ResumeContacts(context.Context) ([]Contact, error)
}
type GetContactsHandler struct {
	Reader GetContactsReader
	Cache  caching.Policy
}

func (h GetContactsHandler) Handle(ctx context.Context) ([]Contact, error) {
	return caching.Read(ctx, h.Cache, "resume-contacts", false, h.Reader.ResumeContacts)
}
