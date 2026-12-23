package postgres

import (
	"context"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
	"time"
)

type IdempotencyRow struct {
	Key         string `gorm:"primaryKey"`
	Fingerprint string
	InquiryID   s.ID
	ExpiresAt   time.Time
}

func (IdempotencyRow) TableName() string { return "inquiry_idempotency" }
func (w Work) FindIdempotency(ctx context.Context, key string) (*ports.Idempotency, error) {
	db := w.DB.WithContext(ctx)
	if e := db.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", key).Error; e != nil {
		return nil, translate(e)
	}
	if e := db.Where("key = ? AND expires_at <= now()", key).Delete(&IdempotencyRow{}).Error; e != nil {
		return nil, translate(e)
	}
	var row IdempotencyRow
	if e := db.Where("key = ?", key).First(&row).Error; e != nil {
		return nil, translate(e)
	}
	return &ports.Idempotency{Fingerprint: row.Fingerprint, InquiryID: row.InquiryID}, nil
}
func (w Work) RecordIdempotency(ctx context.Context, key string, x ports.Idempotency) error {
	return translate(w.DB.WithContext(ctx).Create(&IdempotencyRow{key, x.Fingerprint, x.InquiryID, time.Now().UTC().Add(24 * time.Hour)}).Error)
}

type Job struct {
	ID          s.ID `gorm:"type:uuid;primaryKey"`
	InquiryID   s.ID
	Attempts    int
	AvailableAt time.Time
	LeaseUntil  *time.Time
	LeaseToken  *string
	DoneAt      *time.Time
	FailedAt    *time.Time
	LastError   string
}

func (w Work) EnqueueNotification(ctx context.Context, id s.ID) error {
	return translate(w.DB.WithContext(ctx).Table("notification_jobs").Create(&Job{ID: s.NewID(), InquiryID: id, AvailableAt: time.Now().UTC()}).Error)
}
func (w Work) EnqueueInvalidation(ctx context.Context) error {
	return translate(w.DB.WithContext(ctx).Table("cache_invalidation_jobs").Omit("InquiryID").Create(&Job{ID: s.NewID(), AvailableAt: time.Now().UTC()}).Error)
}
func (s Store) Claim(ctx context.Context, table string) (*Job, error) {
	if table != "notification_jobs" && table != "cache_invalidation_jobs" {
		return nil, errors.New("invalid job queue")
	}
	var j Job
	e := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Raw("SELECT * FROM " + table + " WHERE done_at IS NULL AND failed_at IS NULL AND available_at <= now() AND (lease_until IS NULL OR lease_until < now()) ORDER BY available_at,id FOR UPDATE SKIP LOCKED LIMIT 1").Scan(&j)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return nil
		}
		token := string(sID())
		j.LeaseToken = &token
		return tx.Table(table).Where("id = ?", j.ID).Updates(map[string]any{"lease_until": time.Now().UTC().Add(time.Minute), "lease_token": token}).Error
	})
	if e != nil {
		return nil, e
	}
	if j.ID == "" {
		return nil, nil
	}
	return &j, nil
}
func sID() s.ID { return s.NewID() }
func (st Store) Finish(ctx context.Context, table string, j *Job, successful bool) error {
	if table != "notification_jobs" && table != "cache_invalidation_jobs" {
		return errors.New("invalid job queue")
	}
	now := time.Now().UTC()
	v := map[string]any{"lease_until": nil, "lease_token": nil}
	if successful {
		v["done_at"] = now
		v["last_error"] = ""
	} else {
		n := j.Attempts + 1
		v["attempts"] = n
		v["last_error"] = "delivery failed"
		if n >= 10 && table == "notification_jobs" {
			v["failed_at"] = now
		} else {
			v["available_at"] = now.Add(time.Duration(1<<min(n, 10)) * time.Second)
		}
	}
	return st.DB.WithContext(ctx).Table(table).Where("id = ? AND lease_token = ?", j.ID, j.LeaseToken).Updates(v).Error
}
func (st Store) Inquiry(ctx context.Context, id s.ID) (InquiryRow, error) {
	var row InquiryRow
	e := st.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error
	return row, e
}
func (st Store) Prune(ctx context.Context) error {
	return st.DB.WithContext(ctx).Where("expires_at <= now()").Delete(&IdempotencyRow{}).Error
}
