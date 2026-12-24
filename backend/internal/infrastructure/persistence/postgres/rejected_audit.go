package postgres

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"time"
)

func (r Reader) RecordRejection(ctx context.Context, status int) {
	if status != 401 && status != 403 {
		return
	}
	o := security.CurrentOperation(ctx)
	if o.Action == "" {
		return
	}
	var actor, target *s.ID
	if a, e := security.Current(ctx); e == nil {
		actor = &a.ID
	}
	if o.TargetID.Valid() {
		target = &o.TargetID
	}
	bounded, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_ = r.DB.WithContext(bounded).Exec("INSERT INTO admin_audit_events(id,actor_id,action,target_id,outcome,request_id,created_at) VALUES (?,?,?,?,?,?,now())", s.NewID(), actor, o.Action, target, "denied", o.RequestID).Error
}
