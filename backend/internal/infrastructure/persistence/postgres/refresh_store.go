package postgres

import (
	"context"
	"errors"
	app "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type RefreshTokenRow struct {
	Hash       string `gorm:"primaryKey"`
	SessionID  s.ID
	CreatedAt  time.Time
	ConsumedAt *time.Time
}

func (RefreshTokenRow) TableName() string { return "auth_refresh_tokens" }
func (a AuthStore) RotateRefresh(ctx context.Context, hash, nextHash string) (app.Claims, error) {
	var out app.Claims
	rejected := false
	e := a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var token RefreshTokenRow
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("hash = ?", hash).First(&token).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				rejected = true
				return nil
			}
			return e
		}
		var session AuthSessionRow
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", token.SessionID).First(&session).Error; e != nil {
			return e
		}
		now := time.Now().UTC()
		if token.ConsumedAt != nil {
			rejected = true
			return tx.Model(&AuthSessionRow{}).Where("id = ?", session.ID).Update("revoked_at", now).Error
		}
		var user UserRow
		if e := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", session.UserID).First(&user).Error; e != nil {
			return e
		}
		if session.RevokedAt != nil || !session.ExpiresAt.After(now) || !session.IdleUntil.After(now) || !user.Active || user.Deleted || user.MustChangePassword || user.AuthVersion != session.AuthVersion {
			rejected = true
			return nil
		}
		if e := tx.Model(&RefreshTokenRow{}).Where("hash = ?", hash).Update("consumed_at", now).Error; e != nil {
			return e
		}
		if e := tx.Create(&RefreshTokenRow{Hash: nextHash, SessionID: session.ID, CreatedAt: now}).Error; e != nil {
			return e
		}
		if e := tx.Model(&AuthSessionRow{}).Where("id = ?", session.ID).Update("idle_until", now.Add(24*time.Hour)).Error; e != nil {
			return e
		}
		out = app.Claims{UserID: session.UserID, SessionID: session.ID, AuthVersion: user.AuthVersion}
		operation := security.CurrentOperation(ctx)
		operation.TargetID = session.ID
		audited := security.WithOperation(security.WithActor(ctx, security.Actor{ID: session.UserID, SessionID: session.ID}), operation)
		return (Work{tx}).RecordAudit(audited)
	})
	if e != nil {
		return out, translate(e)
	}
	if rejected {
		return out, s.ErrUnauthorized
	}
	return out, nil
}
func (a AuthStore) RevokeRefresh(ctx context.Context, hash string) error {
	return translate(a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []struct{ ID, UserID s.ID }
		if e := tx.Raw("UPDATE auth_sessions SET revoked_at=now() WHERE id IN (SELECT session_id FROM auth_refresh_tokens WHERE hash = ?) RETURNING id,user_id", hash).Scan(&rows).Error; e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		operation := security.CurrentOperation(ctx)
		operation.TargetID = rows[0].ID
		return (Work{tx}).RecordAudit(security.WithOperation(security.WithActor(ctx, security.Actor{ID: rows[0].UserID, SessionID: rows[0].ID}), operation))
	}))
}
