package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

func (r Reader) ListContacts(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	db := r.DB.WithContext(ctx).Model(&ContactRow{})
	if f.Search != "" {
		return out, s.Invalid("search is not supported on this resource")
	}
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	var rows []ContactRow
	if e := db.Order("id").Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	ids := []s.ID{}
	for _, x := range rows {
		ids = append(ids, x.ID)
	}
	refs := map[s.ID][]s.ID{}
	if len(ids) > 0 {
		var members []ReferenceRow
		if e := db.Session(&gorm.Session{NewDB: true}).WithContext(ctx).Table("contact_links").Where("owner_id IN ?", ids).Order("position,target_id").Find(&members).Error; e != nil {
			return out, translate(e)
		}
		for _, x := range rows {
			refs[x.ID] = []s.ID{}
		}
		for _, x := range members {
			refs[x.OwnerID] = append(refs[x.OwnerID], x.TargetID)
		}
	}
	for _, x := range rows {
		out.Items = append(out.Items, view.Item{ID: x.ID, Version: x.Version, Fields: view.Fields{Email: x.Email, Phone: x.Phone, LinkIDs: refs[x.ID]}})
	}
	return out, nil
}
