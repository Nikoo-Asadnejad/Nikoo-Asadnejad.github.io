package course

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Title                  string  `json:"title"`
	ProviderName           string  `json:"providerName"`
	DurationHours          *int    `json:"durationHours"`
	IssuedOn               *s.Date `json:"issuedOn"`
	Topics                 string  `json:"topics"`
	CredentialKind         string  `json:"credentialKind"`
	CertificateImageURL    string  `json:"certificateImageUrl"`
	CertificateDocumentURL string  `json:"certificateDocumentUrl"`
	CredentialURL          string  `json:"credentialUrl"`
	DisplayOrder           int     `json:"displayOrder"`
}
type Item struct {
	ID s.ID `json:"id"`
	Fields
}
type Result struct {
	ResumeVersion int64 `json:"resumeVersion"`
	Item          Item  `json:"item"`
}
type ListResult struct {
	ResumeVersion int64  `json:"resumeVersion"`
	Items         []Item `json:"items"`
}

func (x Fields) entity(id s.ID) domain.Course {
	return domain.Course{ID: id, Title: x.Title, ProviderName: x.ProviderName, DurationHours: x.DurationHours, IssuedOn: x.IssuedOn, Topics: x.Topics, CredentialKind: x.CredentialKind, CertificateImageURL: x.CertificateImageURL, CertificateDocumentURL: x.CertificateDocumentURL, CredentialURL: x.CredentialURL, DisplayOrder: x.DisplayOrder}
}
func dto(x domain.Course) Item {
	return Item{ID: x.ID, Fields: Fields{Title: x.Title, ProviderName: x.ProviderName, DurationHours: x.DurationHours, IssuedOn: x.IssuedOn, Topics: x.Topics, CredentialKind: x.CredentialKind, CertificateImageURL: x.CertificateImageURL, CertificateDocumentURL: x.CertificateDocumentURL, CredentialURL: x.CredentialURL, DisplayOrder: x.DisplayOrder}}
}

func FromEntity(x domain.Course) Item { return dto(x) }
