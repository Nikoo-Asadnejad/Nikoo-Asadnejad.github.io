package postgres

import (
	"context"
)

func (r Reader) PermissionCatalog(ctx context.Context) ([]string, error) {
	out := []string{}
	e := r.DB.WithContext(ctx).Table("role_permissions").Where("role_id IN (SELECT id FROM roles WHERE is_system)").Distinct().Order("code").Pluck("code", &out).Error
	return out, translate(e)
}
