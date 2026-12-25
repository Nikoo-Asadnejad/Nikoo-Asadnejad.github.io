package postgres

import (
	"context"

	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

// The database owns identity allocation, including identities needed before
// an aggregate insert. Sequences remain safe across transactions and API replicas.
func nextID(ctx context.Context, db *gorm.DB) (s.ID, error) {
	var id s.ID
	if err := db.WithContext(ctx).Raw("SELECT nextval('portfolio_id_seq')::integer").Scan(&id).Error; err != nil {
		return 0, translate(err)
	}
	if !id.Valid() {
		return 0, s.ErrUnavailable
	}
	return id, nil
}

func (w Work) NextID(ctx context.Context) (s.ID, error)      { return nextID(ctx, w.DB) }
func (a AuthStore) NextID(ctx context.Context) (s.ID, error) { return nextID(ctx, a.DB) }
func (r Reader) NextID(ctx context.Context) (s.ID, error)    { return nextID(ctx, r.DB) }
