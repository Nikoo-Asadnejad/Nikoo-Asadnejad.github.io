package postgres

import (
	"context"
	assets "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/assets"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
	"time"
)

func (w Work) RecordAudit(ctx context.Context) error {
	actor, e := security.Current(ctx)
	if e != nil {
		return nil
	}
	operation := security.CurrentOperation(ctx)
	if operation.Action == "" {
		return nil
	}
	var target *s.ID
	if !operation.TargetID.Valid() && w.DB.Statement != nil {
		if scope, ok := w.DB.Statement.Context.Value(auditScopeKey{}).(*auditScope); ok {
			operation.TargetID = scope.TargetID
		}
	}
	if operation.TargetID.Valid() {
		target = &operation.TargetID
	}
	return translate(w.DB.WithContext(ctx).Exec("INSERT INTO admin_audit_events(actor_id,action,target_id,outcome,request_id,created_at) VALUES (?,?,?,?,?,?)", actor.ID, operation.Action, target, "success", operation.RequestID, time.Now().UTC()).Error)
}
func (r Reader) RecordAsset(ctx context.Context, out assets.Receipt, key string) error {
	return translate(r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&assetRow{ID: out.ID, StorageKey: key, URL: out.URL, ContentType: out.ContentType, Size: int64(out.Size), CreatedAt: time.Now().UTC()}).Error; e != nil {
			return e
		}
		operation := security.CurrentOperation(ctx)
		operation.TargetID = out.ID
		return (Work{tx}).RecordAudit(security.WithOperation(ctx, operation))
	}))
}

type assetRow struct {
	ID                           s.ID `gorm:"type:integer;primaryKey;autoIncrement:false"`
	StorageKey, URL, ContentType string
	Size                         int64
	CreatedAt                    time.Time
}

func (assetRow) TableName() string { return "assets" }
