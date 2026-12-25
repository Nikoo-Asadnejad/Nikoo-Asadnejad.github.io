package postgres

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
	"time"
)

type PublishingJob struct {
	ID          s.ID       `json:"id"`
	Generation  s.ID       `json:"generation"`
	RequestedAt time.Time  `json:"requestedAt"`
	AvailableAt time.Time  `json:"availableAt"`
	LeaseUntil  *time.Time `json:"-"`
	Attempts    int        `json:"attempts"`
	Status      string     `json:"status"`
	LastError   string     `json:"lastError"`
}

func (PublishingJob) TableName() string { return "publishing_jobs" }
func (w Work) EnqueueRebuild(ctx context.Context) error {
	return translate(w.DB.WithContext(ctx).Exec("INSERT INTO publishing_jobs(id,generation,requested_at,available_at,attempts,status,last_error) VALUES (?,nextval('portfolio_id_seq'),now(),now(),0,'Pending','') ON CONFLICT(id) DO UPDATE SET generation=excluded.generation,requested_at=now(),available_at=now(),attempts=0,status='Pending',last_error=''", s.WebsitePublishingID).Error)
}
func (r Reader) PublishingJobs(ctx context.Context) ([]PublishingJob, error) {
	out := []PublishingJob{}
	e := r.DB.WithContext(ctx).Order("requested_at DESC").Limit(50).Find(&out).Error
	return out, translate(e)
}
func (st Store) ClaimPublish(ctx context.Context) (*PublishingJob, error) {
	var out *PublishingJob
	e := st.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []PublishingJob
		if e := tx.Raw("SELECT * FROM publishing_jobs WHERE status = 'Pending' AND available_at <= now() AND (lease_until IS NULL OR lease_until < now()) ORDER BY requested_at LIMIT 1 FOR UPDATE SKIP LOCKED").Scan(&rows).Error; e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		x := rows[0]
		if e := tx.Model(&PublishingJob{}).Where("id = ?", x.ID).Update("lease_until", time.Now().Add(time.Minute)).Error; e != nil {
			return e
		}
		out = &x
		return nil
	})
	return out, translate(e)
}
func (st Store) FinishPublish(ctx context.Context, x PublishingJob, success bool) error {
	attempts := x.Attempts + 1
	status := "Pending"
	message := "build trigger delivery failed"
	if success {
		status = "Triggered"
		message = ""
	} else if attempts >= 5 {
		status = "Failed"
	}
	return translate(st.DB.WithContext(ctx).Model(&PublishingJob{}).Where("id = ? AND generation = ?", x.ID, x.Generation).Updates(map[string]any{"attempts": attempts, "status": status, "last_error": message, "lease_until": nil, "available_at": time.Now().Add(time.Duration(1<<min(attempts, 8)) * time.Second)}).Error)
}
