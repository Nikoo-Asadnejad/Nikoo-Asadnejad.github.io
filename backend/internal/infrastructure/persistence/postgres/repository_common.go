package postgres

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
	"time"
)

type JSON[T any] struct{ ValueData T }

func (j JSON[T]) Value() (driver.Value, error) {
	b, e := json.Marshal(j.ValueData)
	return string(b), e
}

func (j *JSON[T]) Scan(src any) error {
	switch x := src.(type) {
	case []byte:
		return json.Unmarshal(x, &j.ValueData)
	case string:
		return json.Unmarshal([]byte(x), &j.ValueData)
	case nil:
		return nil
	default:
		return fmt.Errorf("invalid JSON database type")
	}
}

func (JSON[T]) GormDataType() string { return "jsonb" }

type Base struct {
	ID                   s.ID `gorm:"type:integer;primaryKey;autoIncrement:false"`
	Version              int64
	CreatedAt, UpdatedAt time.Time
}

func base(r s.Root) Base {
	now := time.Now().UTC()
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
	if r.UpdatedAt.IsZero() {
		r.UpdatedAt = now
	}
	return Base{r.ID, r.Version, r.CreatedAt, r.UpdatedAt}
}

func (b *Base) setNewVersion(version int64) { b.Version = version; b.UpdatedAt = time.Now().UTC() }

func root(b Base) s.Root {
	return s.Root{ID: b.ID, Version: b.Version, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt}
}

func translate(e error) error {
	if e == nil {
		return nil
	}
	if errors.Is(e, s.ErrUnauthorized) || errors.Is(e, s.ErrForbidden) || errors.Is(e, s.ErrInvalid) || errors.Is(e, s.ErrConflict) || errors.Is(e, s.ErrNotFound) {
		return e
	}
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return s.ErrNotFound
	}
	if errors.Is(e, gorm.ErrDuplicatedKey) || errors.Is(e, gorm.ErrForeignKeyViolated) {
		return s.ErrConflict
	}
	return fmt.Errorf("%w: database operation failed", s.ErrUnavailable)
}

type repository[D any, M any] struct {
	db          *gorm.DB
	to          func(*D) M
	from        func(M) *D
	validate    func(*D) error
	getRelated  func(*gorm.DB, *D, s.ID) error
	saveRelated func(*gorm.DB, *D, s.ID) error
	id          func(*D) s.ID
}

func (r repository[D, M]) GetByID(ctx context.Context, id s.ID) (*D, error) {
	var m M
	db := r.db.WithContext(ctx)
	if e := db.Where("id = ?", id).First(&m).Error; e != nil {
		return nil, translate(e)
	}
	x := r.from(m)
	if r.getRelated != nil {
		if e := r.getRelated(db, x, id); e != nil {
			return nil, translate(e)
		}
	}
	return x, nil
}

func (r repository[D, M]) Add(ctx context.Context, x *D) error {
	if e := r.validate(x); e != nil {
		return e
	}
	m := r.to(x)
	r.markAuditTarget(r.id(x))
	db := r.db.WithContext(ctx)
	if e := db.Create(&m).Error; e != nil {
		return translate(e)
	}
	if r.saveRelated != nil {
		return translate(r.saveRelated(db, x, r.id(x)))
	}
	return nil
}

func (r repository[D, M]) Save(ctx context.Context, x *D, expected int64) error {
	if e := r.validate(x); e != nil {
		return e
	}
	if expected < 1 {
		return s.ErrConflict
	}
	m := r.to(x)
	r.markAuditTarget(r.id(x))
	db := r.db.WithContext(ctx)
	versioned, ok := any(&m).(interface{ setNewVersion(int64) })
	if !ok {
		return fmt.Errorf("persistence model missing version support")
	}
	versioned.setNewVersion(expected + 1)
	q := db.Model(new(M)).Where("id = ? AND version = ?", r.id(x), expected).Select("*").Omit("ID", "CreatedAt").Updates(&m)
	if q.Error != nil {
		return translate(q.Error)
	}
	if q.RowsAffected != 1 {
		return s.ErrConflict
	}
	if r.saveRelated != nil {
		return translate(r.saveRelated(db, x, r.id(x)))
	}
	return nil
}

func (r repository[D, M]) Delete(ctx context.Context, id s.ID, v int64) error {
	r.markAuditTarget(id)
	q := r.db.WithContext(ctx).Where("id = ? AND version = ?", id, v).Delete(new(M))
	if q.Error != nil {
		return translate(q.Error)
	}
	if q.RowsAffected != 1 {
		return s.ErrConflict
	}
	return nil
}

func (r repository[D, M]) markAuditTarget(id s.ID) {
	if r.db.Statement != nil && r.db.Statement.Context != nil {
		if scope, ok := r.db.Statement.Context.Value(auditScopeKey{}).(*auditScope); ok {
			scope.TargetID = id
		}
	}
}
