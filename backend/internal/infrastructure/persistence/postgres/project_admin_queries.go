package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project/admin"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
)

func (r Reader) AdminProjects(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	db := r.DB.WithContext(ctx).Model(&ProjectRow{})
	if f.Search != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(f.Search) + "%"
		db = db.Where("title ILIKE ? ESCAPE '!' OR description ILIKE ? ESCAPE '!'", pattern, pattern)
	}
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	var rows []ProjectRow
	if e := db.Order("id").Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	ownerIDs := []s.ID{}
	for _, row := range rows {
		ownerIDs = append(ownerIDs, row.ID)
	}
	members := map[s.ID][]Membership{}
	if len(ownerIDs) > 0 {
		var raw []Membership
		if e := r.DB.WithContext(ctx).Table("project_skills").Where("owner_id IN ?", ownerIDs).Order("position,skill_id").Find(&raw).Error; e != nil {
			return out, translate(e)
		}
		for _, v := range raw {
			members[v.OwnerID] = append(members[v.OwnerID], v)
		}
	}
	for _, row := range rows {
		x := fromProject(row)
		x.SkillIDs = ids(members[row.ID])
		x.FeaturedSkillIDs = featured(members[row.ID])
		out.Items = append(out.Items, view.FromEntity(x))
	}
	return out, nil
}
