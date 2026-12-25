package postgres

import (
	skillview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

func skillDTO(m SkillRow) skillview.Skill {
	var l *string
	if m.Level != nil {
		x := string(*m.Level)
		l = &x
	}
	return skillview.Skill{ID: m.ID.String(), Name: m.Name, Level: l, IconKey: m.IconKey}
}

func memberDTO(db *gorm.DB, table string, owners []s.ID) (map[s.ID][]skillview.Skill, map[s.ID][]string, error) {
	type row struct {
		SkillRow
		OwnerID          s.ID
		Position         int
		FeaturedPosition *int
	}
	var rows []row
	out := map[s.ID][]skillview.Skill{}
	f := map[s.ID][]string{}
	if len(owners) == 0 {
		return out, f, nil
	}
	e := db.Table(table+" AS m").Select("skills.*, m.owner_id, m.position, m.featured_position").Joins("JOIN skills ON skills.id = m.skill_id").Where("m.owner_id IN ?", owners).Order("m.owner_id,m.position,skills.id").Scan(&rows).Error
	if e != nil {
		return nil, nil, e
	}
	positions := map[s.ID]map[int]string{}
	for _, m := range rows {
		out[m.OwnerID] = append(out[m.OwnerID], skillDTO(m.SkillRow))
		if m.FeaturedPosition != nil {
			if positions[m.OwnerID] == nil {
				positions[m.OwnerID] = map[int]string{}
			}
			positions[m.OwnerID][*m.FeaturedPosition] = m.Name
		}
	}
	for id, items := range positions {
		for i := 0; i < len(items); i++ {
			if v, ok := items[i]; ok {
				f[id] = append(f[id], v)
			}
		}
	}
	return out, f, nil
}

func names(a []skillview.Skill) []string {
	n := []string{}
	for _, v := range a {
		n = append(n, v.Name)
	}
	return n
}
