package postgres

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type Membership struct {
	OwnerID          s.ID
	SkillID          s.ID
	Position         int
	FeaturedPosition *int
}

type ProjectMembership struct {
	ResumeID, ProjectID s.ID
	Position            int
}

func (ProjectMembership) TableName() string { return "resume_projects" }

func getMembers(db *gorm.DB, table string, id s.ID) ([]Membership, error) {
	var rows []Membership
	e := db.Table(table).Where("owner_id = ?", id).Order("position, skill_id").Find(&rows).Error
	return rows, e
}

func ids(rows []Membership) []s.ID {
	r := make([]s.ID, 0, len(rows))
	for _, m := range rows {
		r = append(r, m.SkillID)
	}
	return r
}

func setMembers(db *gorm.DB, table string, id s.ID, all, featured []s.ID) error {
	if e := db.Table(table).Where("owner_id = ?", id).Delete(&Membership{}).Error; e != nil {
		return e
	}
	fp := map[s.ID]int{}
	for n, v := range featured {
		fp[v] = n
	}
	rows := make([]Membership, 0, len(all))
	for n, v := range all {
		m := Membership{OwnerID: id, SkillID: v, Position: n}
		if k, ok := fp[v]; ok {
			m.FeaturedPosition = &k
		}
		rows = append(rows, m)
	}
	if len(rows) > 0 {
		return db.Table(table).Create(&rows).Error
	}
	return nil
}

func featured(rows []Membership) []s.ID {
	out := []s.ID{}
	for i := 0; i < len(rows); i++ {
		for _, m := range rows {
			if m.FeaturedPosition != nil && *m.FeaturedPosition == i {
				out = append(out, m.SkillID)
			}
		}
	}
	return out
}

func childrenRows[T any](db *gorm.DB, id s.ID) ([]T, error) {
	rows := []T{}
	e := db.Where("resume_id = ?", id).Order("display_order, id").Find(&rows).Error
	return rows, e
}

func replaceChildren[T any](db *gorm.DB, id s.ID, rows []T) error {
	if e := db.Where("resume_id = ?", id).Delete(new(T)).Error; e != nil {
		return e
	}
	if len(rows) > 0 {
		return db.Create(&rows).Error
	}
	return nil
}

// repository is an infrastructure-only implementation helper. Each domain port remains typed.
