package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/article"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"time"
)

type ArticleRow struct {
	ContentLanguage   string
	ContentModifiedAt *time.Time
	Base
	Slug          string
	Title         string
	Description   string
	MediumURL     string
	Body          string
	Image         JSON[s.ImageReference]
	Metadata      JSON[article.Metadata]
	Type          s.ContentType
	Status        s.Status
	PublishedOn   s.Date
	DisplayOrder  int
	FeaturedOrder *int
}

func (ArticleRow) TableName() string { return "articles" }

func toArticle(x *article.Article) ArticleRow {
	if x.ContentLanguage == "" {
		x.ContentLanguage = "en"
	}
	return ArticleRow{Base: base(x.Root), ContentLanguage: x.ContentLanguage, ContentModifiedAt: x.ContentModifiedAt, Slug: x.Slug, Title: x.Title, Description: x.Description, MediumURL: x.MediumURL, Body: x.Body, Image: JSON[s.ImageReference]{x.Image}, Metadata: JSON[article.Metadata]{x.Metadata}, Type: x.Type, Status: x.Status, PublishedOn: x.PublishedOn, DisplayOrder: x.DisplayOrder, FeaturedOrder: x.FeaturedOrder}
}

func fromArticle(m ArticleRow) *article.Article {
	return &article.Article{Root: root(m.Base), ContentLanguage: m.ContentLanguage, ContentModifiedAt: m.ContentModifiedAt, Ordering: s.Ordering{DisplayOrder: m.DisplayOrder, FeaturedOrder: m.FeaturedOrder}, Slug: m.Slug, Title: m.Title, Description: m.Description, MediumURL: m.MediumURL, Body: m.Body, Image: m.Image.ValueData, Metadata: m.Metadata.ValueData, Type: m.Type, Status: m.Status, PublishedOn: m.PublishedOn}
}

func (w Work) Articles() article.Repository {
	return repository[article.Article, ArticleRow]{w.DB, toArticle, fromArticle, func(x *article.Article) error { return x.Validate() }, nil, nil, func(x *article.Article) s.ID { return x.ID }}
}
