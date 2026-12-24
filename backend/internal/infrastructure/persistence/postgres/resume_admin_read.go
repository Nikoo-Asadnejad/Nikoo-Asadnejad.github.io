package postgres

import (
	"context"
	"database/sql"
	"gorm.io/gorm"
)

// A coherent version/child snapshot prevents exposing mixed revisions in admin read DTOs.
func adminResumeRead(ctx context.Context, r Reader, fn func(*gorm.DB, ResumeRow) error) error {
	return translate(r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var parent ResumeRow
		if e := tx.Select("id,version").First(&parent).Error; e != nil {
			return e
		}
		return fn(tx, parent)
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}))
}
