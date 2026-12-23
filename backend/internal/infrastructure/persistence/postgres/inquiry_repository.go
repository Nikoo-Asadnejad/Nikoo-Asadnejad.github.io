package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/inquiry"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type InquiryRow struct {
	Base
	Name    string
	Email   string
	Subject string
	Message string
	Status  inquiry.Status
}

func (InquiryRow) TableName() string { return "inquiries" }

func toInquiry(x *inquiry.Inquiry) InquiryRow {
	return InquiryRow{Base: base(x.Root), Name: x.Name, Email: x.Email, Subject: x.Subject, Message: x.Message, Status: x.Status}
}

func fromInquiry(m InquiryRow) *inquiry.Inquiry {
	return &inquiry.Inquiry{Root: root(m.Base), Name: m.Name, Email: m.Email, Subject: m.Subject, Message: m.Message, Status: m.Status}
}

func (w Work) Inquiries() inquiry.Repository {
	return repository[inquiry.Inquiry, InquiryRow]{w.DB, toInquiry, fromInquiry, func(x *inquiry.Inquiry) error { return x.Validate() }, nil, nil, func(x *inquiry.Inquiry) s.ID { return x.ID }}
}
