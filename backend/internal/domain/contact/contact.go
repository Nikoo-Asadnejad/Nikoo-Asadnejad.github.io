package contact

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/mail"
	"strings"
)

type Contact struct {
	s.Root
	Email, Phone string
	LinkIDs      []s.ID
}

func (x Contact) Validate() error {
	if e := x.Root.Validate(); e != nil {
		return e
	}
	if x.Email == "" && x.Phone == "" {
		return s.Invalid("email or phone required")
	}
	if x.Email != "" {
		a, e := mail.ParseAddress(x.Email)
		if e != nil || a.Address != x.Email || len(x.Email) > 254 {
			return s.Invalid("invalid email")
		}
	}
	if len(x.Phone) > 40 || strings.ContainsAny(x.Phone, "\r\n\t\x00") || (x.Phone != "" && strings.TrimSpace(x.Phone) == "") || !s.UniqueIDs(x.LinkIDs) {
		return s.Invalid("invalid contact")
	}
	return nil
}

type Repository interface {
	GetByID(context.Context, s.ID) (*Contact, error)
	Add(context.Context, *Contact) error
	Save(context.Context, *Contact, int64) error
	Delete(context.Context, s.ID, int64) error
}
