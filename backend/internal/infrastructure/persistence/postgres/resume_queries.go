package postgres

import (
	"context"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) Summary(ctx context.Context) ([]string, error) {
	var m ResumeRow
	e := r.DB.WithContext(ctx).Select("id,summary").First(&m).Error
	return nonnil(m.Summary.ValueData), translate(e)
}

func (r Reader) CV(ctx context.Context) (resumeview.CV, error) {
	var m ResumeRow
	e := r.DB.WithContext(ctx).Select("id,cv_document_url,cv_preview_url").First(&m).Error
	return resumeview.CV{DocumentURL: m.CVDocumentURL, PreviewURL: m.CVPreviewURL}, translate(e)
}

func (r Reader) resumeID(ctx context.Context) (s.ID, error) {
	var m ResumeRow
	e := r.DB.WithContext(ctx).Select("id").First(&m).Error
	return m.ID, e
}

func resumeRows[T any](ctx context.Context, r Reader) ([]T, error) {
	id, e := r.resumeID(ctx)
	if e != nil {
		return nil, e
	}
	return childrenRows[T](r.DB.WithContext(ctx), id)
}

var _ resumeview.GetSummaryReader = Reader{}
var _ resumeview.GetCVReader = Reader{}
var _ resumeview.GetExperiencesReader = Reader{}
var _ resumeview.GetEducationReader = Reader{}
var _ resumeview.GetCertificatesReader = Reader{}
var _ resumeview.GetLanguagesReader = Reader{}
var _ resumeview.GetLinksReader = Reader{}
var _ resumeview.GetSkillsReader = Reader{}
var _ resumeview.GetProjectsReader = Reader{}
