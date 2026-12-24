package article

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
	"time"
)

type Article struct {
	ContentLanguage   string           `json:"contentLanguage"`
	ContentModifiedAt *time.Time       `json:"contentModifiedAt,omitempty"`
	ID                string           `json:"id"`
	Slug              string           `json:"slug"`
	Title             string           `json:"title"`
	Description       string           `json:"description"`
	Abstract          string           `json:"abstract"`
	MediumURL         string           `json:"mediumUrl"`
	URL               string           `json:"url"`
	PublishedOn       string           `json:"publishedOn"`
	Published         string           `json:"published"`
	Image             *readmodel.Image `json:"image,omitempty"`
	Metadata          Metadata         `json:"metadata"`
	Body              string           `json:"body,omitempty"`
	Type              string           `json:"type"`
	Featured          bool             `json:"featured"`
	DisplayOrder      int              `json:"displayOrder"`
	FeaturedOrder     *int             `json:"featuredOrder"`
}
type Metadata struct {
	SEOTitle       string   `json:"seoTitle,omitempty"`
	SEODescription string   `json:"seoDescription,omitempty"`
	Tags           []string `json:"tags"`
}
