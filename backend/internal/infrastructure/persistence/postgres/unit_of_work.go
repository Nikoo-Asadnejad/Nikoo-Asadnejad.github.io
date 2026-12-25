package postgres

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type auditScopeKey struct{}
type auditScope struct{ TargetID s.ID }
type Work struct{ DB *gorm.DB }

type Store struct{ DB *gorm.DB }

func (s Store) Within(ctx context.Context, fn func(ports.Work) error) error {
	ctx = context.WithValue(ctx, auditScopeKey{}, &auditScope{})
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(Work{tx}) })
}
