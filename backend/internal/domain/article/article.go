package article

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
)

type Metadata struct {
	SEOTitle, SEODescription string
	Tags                     []string
}
type Article struct {
	s.Root
	s.Ordering
	Slug, Title, Description, MediumURL, Body string
	Image                                     s.ImageReference
	Metadata                                  Metadata
	Type                                      s.ContentType
	Status                                    s.Status
	PublishedOn                               s.Date
}

func (a Article) Validate() error {
	if e := a.Root.Validate(); e != nil {
		return e
	}
	if !s.ValidSlug(a.Slug) || !s.Required(a.Title, 300) || !s.Required(a.Description, 20000) || !a.Image.Valid(true) || !s.URL(a.MediumURL, true, false) || len(a.Body) > 2<<20 || !a.Type.Valid() || !a.Status.Valid() || !a.Ordering.Valid() {
		return s.Invalid("invalid article")
	}
	if a.PublishedOn != "" && !a.PublishedOn.Valid() {
		return s.Invalid("invalid publication date")
	}
	if a.Status == s.Published && (a.MediumURL == "" && strings.TrimSpace(a.Body) == "" || a.PublishedOn == "") {
		return s.Invalid("published article needs content and date")
	}
	return nil
}
func (a *Article) Feature(v bool) {
	a.Type = s.Normal
	if v {
		a.Type = s.Featured
	}
}
func (a *Article) Publish() error {
	q := *a
	q.Status = s.Published
	if err := q.Validate(); err != nil {
		return err
	}
	*a = q
	return nil
}
func (a *Article) Archive() { a.Status = s.Archived }

type Repository interface {
	GetByID(context.Context, s.ID) (*Article, error)
	Add(context.Context, *Article) error
	Save(context.Context, *Article, int64) error
	Delete(context.Context, s.ID, int64) error
}
