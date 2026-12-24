package admin

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/article"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"time"
)

type Image struct {
	URL     string `json:"url"`
	AltText string `json:"altText"`
	Width   *int   `json:"width"`
	Height  *int   `json:"height"`
}

func (x Image) entity() s.ImageReference {
	return s.ImageReference{URL: x.URL, AltText: x.AltText, Width: x.Width, Height: x.Height}
}
func image(x s.ImageReference) Image { return Image{x.URL, x.AltText, x.Width, x.Height} }

type Metadata struct {
	SEOTitle       string   `json:"seoTitle"`
	SEODescription string   `json:"seoDescription"`
	Tags           []string `json:"tags"`
}

type Fields struct {
	ContentLanguage string        `json:"contentLanguage"`
	Slug            string        `json:"slug"`
	Title           string        `json:"title"`
	Description     string        `json:"description"`
	MediumURL       string        `json:"mediumUrl"`
	Body            string        `json:"body"`
	Image           Image         `json:"image"`
	Metadata        Metadata      `json:"metadata"`
	Type            s.ContentType `json:"type"`
	Status          s.Status      `json:"status"`
	PublishedOn     s.Date        `json:"publishedOn"`
	DisplayOrder    int           `json:"displayOrder"`
	FeaturedOrder   *int          `json:"featuredOrder"`
}
type Item struct {
	ContentModifiedAt *time.Time `json:"contentModifiedAt,omitempty"`
	ID                s.ID       `json:"id"`
	Version           int64      `json:"version"`
	Fields
}

func FromEntity(x *domain.Article) Item {
	return Item{ID: x.ID, Version: x.Version, ContentModifiedAt: x.ContentModifiedAt, Fields: Fields{ContentLanguage: x.ContentLanguage, Slug: x.Slug, Title: x.Title, Description: x.Description, MediumURL: x.MediumURL, Body: x.Body, Image: image(x.Image), Metadata: Metadata{x.Metadata.SEOTitle, x.Metadata.SEODescription, x.Metadata.Tags}, Type: x.Type, Status: x.Status, PublishedOn: x.PublishedOn, DisplayOrder: x.DisplayOrder, FeaturedOrder: x.FeaturedOrder}}
}
func (x Fields) entity(root s.Root) *domain.Article {
	return &domain.Article{Root: root, ContentLanguage: x.ContentLanguage, Slug: x.Slug, Title: x.Title, Description: x.Description, MediumURL: x.MediumURL, Body: x.Body, Image: x.Image.entity(), Metadata: domain.Metadata{SEOTitle: x.Metadata.SEOTitle, SEODescription: x.Metadata.SEODescription, Tags: x.Metadata.Tags}, Type: x.Type, Status: x.Status, PublishedOn: x.PublishedOn, Ordering: s.Ordering{DisplayOrder: x.DisplayOrder, FeaturedOrder: x.FeaturedOrder}}
}
