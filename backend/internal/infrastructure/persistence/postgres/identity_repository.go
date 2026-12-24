package postgres

import (
	"context"
	app "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/role"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"gorm.io/gorm"
	"strings"
)

type RoleRow struct {
	Base
	Name, NormalizedName, Description string
	IsSystem                          bool
}

func (RoleRow) TableName() string { return "roles" }
func toUser(u *user.User) UserRow {
	return UserRow{Base: base(u.Root), Username: u.Username, NormalizedUsername: u.NormalizedUsername, DisplayName: u.DisplayName, Email: u.Email, PasswordHash: u.PasswordHash, Active: u.Active, Deleted: u.Deleted, MustChangePassword: u.MustChangePassword, AuthVersion: u.AuthVersion}
}
func fromUser(u UserRow) *user.User {
	return &user.User{Root: root(u.Base), Username: u.Username, NormalizedUsername: u.NormalizedUsername, DisplayName: u.DisplayName, Email: u.Email, PasswordHash: u.PasswordHash, Active: u.Active, Deleted: u.Deleted, MustChangePassword: u.MustChangePassword, AuthVersion: u.AuthVersion}
}
func (w Work) Users() user.Repository {
	return repository[user.User, UserRow]{w.DB, toUser, fromUser, func(u *user.User) error { return u.Validate() }, func(db *gorm.DB, u *user.User, id s.ID) error {
		return db.Table("user_roles").Where("user_id = ?", id).Order("role_id").Pluck("role_id", &u.RoleIDs).Error
	}, func(db *gorm.DB, u *user.User, id s.ID) error {
		if e := db.Exec("DELETE FROM user_roles WHERE user_id = ?", id).Error; e != nil {
			return e
		}
		for _, rid := range u.RoleIDs {
			if e := db.Exec("INSERT INTO user_roles(user_id,role_id) VALUES (?,?)", id, rid).Error; e != nil {
				return e
			}
		}
		return nil
	}, func(u *user.User) s.ID { return u.ID }}
}
func toRole(x *role.Role) RoleRow {
	return RoleRow{Base: base(x.Root), Name: x.Name, NormalizedName: strings.ToLower(strings.TrimSpace(x.Name)), Description: x.Description, IsSystem: x.IsSystem}
}
func fromRole(x RoleRow) *role.Role {
	return &role.Role{Root: root(x.Base), Name: x.Name, Description: x.Description, IsSystem: x.IsSystem}
}
func (w Work) Roles() role.Repository {
	return repository[role.Role, RoleRow]{w.DB, toRole, fromRole, func(x *role.Role) error { return x.Validate() }, func(db *gorm.DB, x *role.Role, id s.ID) error {
		return db.Table("role_permissions").Where("role_id = ?", id).Order("code").Pluck("code", &x.PermissionCodes).Error
	}, func(db *gorm.DB, x *role.Role, id s.ID) error {
		if e := db.Exec("DELETE FROM role_permissions WHERE role_id = ?", id).Error; e != nil {
			return e
		}
		for _, code := range x.PermissionCodes {
			if e := db.Exec("INSERT INTO role_permissions(role_id,code) VALUES (?,?)", id, code).Error; e != nil {
				return e
			}
		}
		return nil
	}, func(x *role.Role) s.ID { return x.ID }}
}
func (w Work) LockIdentity(ctx context.Context) error {
	return translate(w.DB.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(604229104)").Error)
}
func (w Work) ActiveOwnerCount(ctx context.Context) (int64, error) {
	var n int64
	e := w.DB.WithContext(ctx).Table("users u").Joins("JOIN user_roles ur ON ur.user_id=u.id").Where("u.active AND NOT u.deleted AND NOT u.must_change_password AND ur.role_id = ?", s.StableID("role:Owner")).Count(&n).Error
	return n, translate(e)
}

func (w Work) RefreshActor(ctx context.Context) (security.Actor, error) {
	a, e := security.Current(ctx)
	if e != nil {
		return security.Actor{}, e
	}
	return (AuthStore{DB: w.DB}).SessionActor(ctx, app.Claims{UserID: a.ID, SessionID: a.SessionID, AuthVersion: a.AuthVersion})
}
