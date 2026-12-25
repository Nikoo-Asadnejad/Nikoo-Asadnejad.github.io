package postgres

import (
	"context"
	articleview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func articleDTO(m ArticleRow, detail bool) articleview.Article {
	var im *readmodel.Image
	if m.Image.ValueData.URL != "" {
		x := image(m.Image.ValueData)
		im = &x
	}
	body := ""
	if detail {
		body = m.Body
	}
	meta := m.Metadata.ValueData
	return articleview.Article{ContentLanguage: m.ContentLanguage, ContentModifiedAt: m.ContentModifiedAt, ID: m.ID.String(), Slug: m.Slug, Title: m.Title, Description: m.Description, Abstract: m.Description, MediumURL: m.MediumURL, URL: m.MediumURL, PublishedOn: string(m.PublishedOn), Published: dateText(string(m.PublishedOn)), Image: im, Metadata: articleview.Metadata{SEOTitle: meta.SEOTitle, SEODescription: meta.SEODescription, Tags: nonnil(meta.Tags)}, Body: body, Type: string(m.Type), Featured: m.Type == s.Featured, DisplayOrder: m.DisplayOrder, FeaturedOrder: m.FeaturedOrder}
}

func (r Reader) Articles(ctx context.Context, f query.Filter, featured bool) (query.Page[articleview.Article], error) {
	rows, n, e := list[ArticleRow](r.DB.WithContext(ctx).Omit("body"), f, featured)
	items := []articleview.Article{}
	for _, m := range rows {
		items = append(items, articleDTO(m, false))
	}
	return query.Page[articleview.Article]{Items: items, Page: f.Page, Limit: f.Limit, Total: n}, translate(e)
}

func (r Reader) Article(ctx context.Context, slug string) (articleview.Article, error) {
	var m ArticleRow
	e := r.DB.WithContext(ctx).Where("slug = ? AND status = ?", slug, s.Published).First(&m).Error
	return articleDTO(m, true), translate(e)
}

var _ articleview.ListArticlesReader = Reader{}
var _ articleview.ListFeaturedReader = Reader{}
var _ articleview.GetArticleReader = Reader{}
