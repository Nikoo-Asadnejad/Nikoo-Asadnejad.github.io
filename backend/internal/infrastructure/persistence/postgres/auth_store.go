package postgres

import (
	"context"
	app "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"gorm.io/gorm"
	"time"
)

type UserRow struct {
	DisplayName, Email          string
	Deleted, MustChangePassword bool
	Base
	Username, NormalizedUsername, PasswordHash string
	Active                                     bool
	AuthVersion                                int64
}

func (UserRow) TableName() string { return "users" }

type AuthSessionRow struct {
	ID, UserID  s.ID
	AuthVersion int64
	ExpiresAt   time.Time
	IdleUntil   time.Time
	RevokedAt   *time.Time
}

func (AuthSessionRow) TableName() string { return "auth_sessions" }

type AuthStore struct{ DB *gorm.DB }

func (a AuthStore) FindUser(ctx context.Context, name string) (*user.User, error) {
	var x UserRow
	if e := a.DB.WithContext(ctx).Where("normalized_username = ?", name).First(&x).Error; e != nil {
		return nil, translate(e)
	}
	return &user.User{Root: root(x.Base), Username: x.Username, NormalizedUsername: x.NormalizedUsername, PasswordHash: x.PasswordHash, Active: x.Active, DisplayName: x.DisplayName, Email: x.Email, Deleted: x.Deleted, MustChangePassword: x.MustChangePassword, AuthVersion: x.AuthVersion}, nil
}
func (a AuthStore) CreateSession(ctx context.Context, x app.Session) error { // Recheck credentials version/status atomically with session insertion.
	return translate(a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var u UserRow
		if e := tx.Raw("SELECT * FROM users WHERE id = ? FOR SHARE", x.UserID).Scan(&u).Error; e != nil {
			return e
		}
		if !u.Active || u.AuthVersion != x.AuthVersion {
			return s.ErrUnauthorized
		}
		if e := tx.Create(&AuthSessionRow{ID: x.ID, UserID: x.UserID, AuthVersion: x.AuthVersion, ExpiresAt: x.ExpiresAt, IdleUntil: time.Now().UTC().Add(24 * time.Hour)}).Error; e != nil {
			return e
		}
		if x.RefreshHash != "" {
			if e := tx.Create(&RefreshTokenRow{Hash: x.RefreshHash, SessionID: x.ID, CreatedAt: time.Now().UTC()}).Error; e != nil {
				return e
			}
		}
		return (Work{tx}).RecordAudit(security.WithActor(ctx, security.Actor{ID: x.UserID, SessionID: x.ID}))
	}))
}
func (a AuthStore) SessionActor(ctx context.Context, c app.Claims) (security.Actor, error) {
	var x struct{ ID s.ID }
	db := a.DB.WithContext(ctx)
	q := db.Table("auth_sessions se").Select("u.id").Joins("JOIN users u ON u.id = se.user_id").Where("se.id = ? AND u.id = ? AND u.active AND NOT u.deleted AND u.auth_version = ? AND se.auth_version = ? AND se.revoked_at IS NULL AND se.expires_at > now() AND se.idle_until > now()", c.SessionID, c.UserID, c.AuthVersion, c.AuthVersion).Scan(&x)
	if q.Error != nil {
		return security.Actor{}, translate(q.Error)
	}
	if !x.ID.Valid() {
		return security.Actor{}, s.ErrUnauthorized
	}
	var codes []string
	if e := db.Table("role_permissions rp").Joins("JOIN user_roles ur ON ur.role_id = rp.role_id").Where("ur.user_id = ?", c.UserID).Distinct().Pluck("rp.code", &codes).Error; e != nil {
		return security.Actor{}, translate(e)
	}
	var flags struct{ MustChangePassword bool }
	if e := db.Table("users").Select("must_change_password").Where("id = ?", c.UserID).Scan(&flags).Error; e != nil {
		return security.Actor{}, translate(e)
	}
	var owner int64
	if e := db.Table("user_roles").Where("user_id = ? AND role_id = ?", c.UserID, s.OwnerRoleID).Count(&owner).Error; e != nil {
		return security.Actor{}, translate(e)
	}
	return security.Actor{AuthVersion: c.AuthVersion, IsOwner: owner > 0, MustChangePassword: flags.MustChangePassword, ID: c.UserID, SessionID: c.SessionID, Permissions: codes}, nil
}
func (a AuthStore) RevokeSession(ctx context.Context, id s.ID) error {
	return translate(a.DB.WithContext(ctx).Model(&AuthSessionRow{}).Where("id = ?", id).Update("revoked_at", time.Now().UTC()).Error)
}
func (a AuthStore) Bootstrap(ctx context.Context, username, hash string) error {
	return a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Exec("SELECT pg_advisory_xact_lock(604229104)").Error; e != nil {
			return e
		}
		var count int64
		if e := tx.Model(&UserRow{}).Count(&count).Error; e != nil {
			return e
		}
		if count != 0 {
			return s.ErrConflict
		}
		id, e := nextID(ctx, tx)
		if e != nil {
			return e
		}
		u := user.User{Root: s.NewRoot(id), Username: username, NormalizedUsername: user.Normalize(username), PasswordHash: hash, Active: true, AuthVersion: 1}
		if e := u.Validate(); e != nil {
			return e
		}
		row := UserRow{Base: base(u.Root), Username: u.Username, NormalizedUsername: u.NormalizedUsername, PasswordHash: hash, Active: true, AuthVersion: 1}
		if e := tx.Create(&row).Error; e != nil {
			return e
		}
		q := tx.Exec("INSERT INTO user_roles(user_id,role_id) SELECT ?,id FROM roles WHERE name = 'Owner'", u.ID)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected != 1 {
			return s.ErrConflict
		}
		return nil
	})
}

var _ app.Store = AuthStore{}
