package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/role"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) AdminRoles(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	if f.Search != "" {
		return out, s.Invalid("search not supported")
	}
	db := r.DB.WithContext(ctx).Model(&RoleRow{})
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	var rows []RoleRow
	if e := db.Order("id").Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	for _, row := range rows {
		x, e := (Work{r.DB}).Roles().GetByID(ctx, row.ID)
		if e != nil {
			return out, e
		}
		out.Items = append(out.Items, view.FromEntity(x))
	}
	return out, nil
}
