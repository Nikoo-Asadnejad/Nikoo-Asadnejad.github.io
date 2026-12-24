package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type ContactRow struct {
	Base
	Email, Phone string
}

func (ContactRow) TableName() string { return "contacts" }
func toContact(x *contact.Contact) ContactRow {
	return ContactRow{Base: base(x.Root), Email: x.Email, Phone: x.Phone}
}
func fromContact(m ContactRow) *contact.Contact {
	return &contact.Contact{Root: root(m.Base), Email: m.Email, Phone: m.Phone}
}
func (w Work) Contacts() contact.Repository {
	return repository[contact.Contact, ContactRow]{w.DB, toContact, fromContact, func(x *contact.Contact) error { return x.Validate() }, loadContact, saveContact, func(x *contact.Contact) s.ID { return x.ID }}
}
