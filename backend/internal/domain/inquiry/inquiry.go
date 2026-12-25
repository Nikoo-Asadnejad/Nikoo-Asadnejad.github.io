package inquiry

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/mail"
	"strings"
	"unicode/utf8"
)

type Status string

const (
	New      Status = "New"
	Read     Status = "Read"
	Resolved Status = "Resolved"
	Archived Status = "Archived"
)

type Inquiry struct {
	s.Root
	Name, Email, Subject, Message string
	Status                        Status
}

func Create(id s.ID, name, email, subject, message string) (*Inquiry, error) {
	i := &Inquiry{Root: s.NewRoot(id), Name: strings.TrimSpace(name), Email: strings.TrimSpace(email), Subject: strings.TrimSpace(subject), Message: strings.TrimSpace(message), Status: New}
	return i, i.Validate()
}
func (i Inquiry) Validate() error {
	if e := i.Root.Validate(); e != nil {
		return e
	}
	a, e := mail.ParseAddress(i.Email)
	if e != nil || a.Address != i.Email || !s.Required(i.Name, 80) || !s.Required(i.Email, 120) || !s.Required(i.Subject, 120) || !s.Required(i.Message, 2000) || utf8.RuneCountInString(i.Message) < 20 || strings.ContainsAny(i.Subject, "\r\n") {
		return s.Invalid("invalid inquiry fields")
	}
	switch i.Status {
	case New, Read, Resolved, Archived:
		return nil
	}
	return s.Invalid("invalid status")
}

type Repository interface {
	GetByID(context.Context, s.ID) (*Inquiry, error)
	Add(context.Context, *Inquiry) error
	Save(context.Context, *Inquiry, int64) error
	Delete(context.Context, s.ID, int64) error
}
