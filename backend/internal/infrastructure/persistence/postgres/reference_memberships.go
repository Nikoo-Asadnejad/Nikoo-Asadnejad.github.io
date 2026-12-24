package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type ReferenceRow struct {
	OwnerID, TargetID s.ID
	Position          int
}

func loadReferences(db *gorm.DB, table string, id s.ID) ([]s.ID, error) {
	var rows []ReferenceRow
	e := db.Table(table).Where("owner_id = ?", id).Order("position,target_id").Find(&rows).Error
	ids := []s.ID{}
	for _, v := range rows {
		ids = append(ids, v.TargetID)
	}
	return ids, e
}
func saveReferences(db *gorm.DB, table string, id s.ID, ids []s.ID) error {
	if e := db.Table(table).Where("owner_id = ?", id).Delete(&ReferenceRow{}).Error; e != nil {
		return e
	}
	rows := []ReferenceRow{}
	for n, v := range ids {
		rows = append(rows, ReferenceRow{id, v, n})
	}
	if len(rows) > 0 {
		return db.Table(table).Create(&rows).Error
	}
	return nil
}
func loadContact(db *gorm.DB, x *contact.Contact, id s.ID) error {
	ids, e := loadReferences(db, "contact_links", id)
	x.LinkIDs = ids
	return e
}
func saveContact(db *gorm.DB, x *contact.Contact, id s.ID) error {
	return saveReferences(db, "contact_links", id, x.LinkIDs)
}
