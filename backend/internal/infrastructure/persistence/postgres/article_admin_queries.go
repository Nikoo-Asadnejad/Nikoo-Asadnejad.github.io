package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article/admin"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"strings"
)

func (r Reader) AdminArticles(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	db := r.DB.WithContext(ctx).Model(&ArticleRow{})
	if f.Search != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(f.Search) + "%"
		db = db.Where("title ILIKE ? ESCAPE '!' OR description ILIKE ? ESCAPE '!'", pattern, pattern)
	}
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	var rows []ArticleRow
	if e := db.Order("id").Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	for _, row := range rows {
		x := fromArticle(row)
		out.Items = append(out.Items, view.FromEntity(x))
	}
	return out, nil
}
