package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type Course struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Provider      string  `json:"provider"`
	Issued        string  `json:"issued"`
	IssuedOn      *string `json:"issuedOn"`
	Duration      string  `json:"duration,omitempty"`
	DurationHours *int    `json:"durationHours"`
	Topics        string  `json:"topics"`
	Kind          string  `json:"credentialKind"`
	Preview       string  `json:"preview,omitempty"`
	Document      string  `json:"document,omitempty"`
	CredentialURL string  `json:"credentialUrl,omitempty"`
	DisplayOrder  int     `json:"displayOrder"`
}
type GetCertificatesReader interface {
	Certificates(context.Context) ([]Course, error)
}
type GetCertificatesHandler struct {
	Reader GetCertificatesReader
	Cache  caching.Policy
}

func (h GetCertificatesHandler) Handle(ctx context.Context) ([]Course, error) {
	return caching.Read(ctx, h.Cache, "certificates", false, h.Reader.Certificates)
}
