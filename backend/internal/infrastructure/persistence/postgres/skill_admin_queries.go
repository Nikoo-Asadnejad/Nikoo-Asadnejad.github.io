package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill/admin"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

func (r Reader) AdminSkills(ctx context.Context, f query.Filter) (query.Page[view.Item], error) {
	out := query.Page[view.Item]{Items: []view.Item{}, Page: f.Page, Limit: f.Limit}
	db := r.DB.WithContext(ctx).Model(&SkillRow{})
	if f.Search != "" {
		needle := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(f.Search)) + "%"
		db = db.Where("normalized_name ILIKE ? ESCAPE '!'", needle)
	}
	if e := db.Count(&out.Total).Error; e != nil {
		return out, translate(e)
	}
	db = skillAdminOrder(db, f.Search)
	var rows []SkillRow
	if e := db.Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error; e != nil {
		return out, translate(e)
	}
	for _, row := range rows {
		x := fromSkill(row)
		out.Items = append(out.Items, view.FromEntity(x))
	}
	return out, nil
}

func skillAdminOrder(db *gorm.DB, search string) *gorm.DB {
	if search == "" {
		return db.Order("normalized_name,id")
	}
	prefix := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(search)) + "%"
	return db.Order(clause.OrderBy{Expression: clause.Expr{SQL: "CASE WHEN normalized_name ILIKE ? ESCAPE '!' THEN 0 ELSE 1 END,normalized_name,id", Vars: []any{prefix}}})
}
