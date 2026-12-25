package postgres

import (
	"context"
	"fmt"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
)

func (r Reader) Certificates(ctx context.Context) ([]resumeview.Course, error) {
	rows, e := resumeRows[CourseRow](ctx, r)
	out := []resumeview.Course{}
	for _, m := range rows {
		issued, dur := "", ""
		if m.IssuedOn != nil {
			issued = dateText(string(*m.IssuedOn))
		}
		if m.DurationHours != nil {
			dur = fmt.Sprintf("%dh", *m.DurationHours)
		}
		out = append(out, resumeview.Course{ID: m.ID.String(), Title: m.Title, Provider: m.ProviderName, Issued: issued, IssuedOn: datePtr(m.IssuedOn), Duration: dur, DurationHours: m.DurationHours, Topics: m.Topics, Kind: m.CredentialKind, Preview: m.CertificateImageURL, Document: m.CertificateDocumentURL, CredentialURL: m.CredentialURL, DisplayOrder: m.DisplayOrder})
	}
	return out, translate(e)
}
