package command

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type OrderChange struct {
	ID              s.ID
	ExpectedVersion int64
	DisplayOrder    int
	FeaturedOrder   *int
}

func ValidateOrder(changes []OrderChange) error {
	seen := map[s.ID]bool{}
	if len(changes) == 0 || len(changes) > 200 {
		return s.Invalid("invalid reorder size")
	}
	for _, x := range changes {
		if !x.ID.Valid() || seen[x.ID] || x.ExpectedVersion < 1 || x.DisplayOrder < 0 || x.FeaturedOrder != nil && *x.FeaturedOrder < 0 {
			return s.Invalid("invalid reorder item")
		}
		seen[x.ID] = true
	}
	return nil
}
