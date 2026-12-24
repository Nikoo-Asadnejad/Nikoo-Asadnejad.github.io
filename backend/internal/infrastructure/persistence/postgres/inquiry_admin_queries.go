package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry/admin"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) AdminInquiries(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	db := r.DB.WithContext(ctx).Model(&InquiryRow{})
	if f.Search != "" {
		return out, s.Invalid("unsupported search")
	}
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	var rows []InquiryRow
	if e := db.Order("id").Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	for _, row := range rows {
		x := fromInquiry(row)
		out.Items = append(out.Items, view.FromEntity(x))
	}
	return out, nil
}
