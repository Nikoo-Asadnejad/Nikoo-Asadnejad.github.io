package command

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func EnsureSkills(ctx context.Context, w ports.Work, ids []s.ID) error {
	for _, id := range ids {
		if _, e := w.Skills().GetByID(ctx, id); e != nil {
			return e
		}
	}
	return nil
}
func EnsureProjects(ctx context.Context, w ports.Work, ids []s.ID) error {
	for _, id := range ids {
		if _, e := w.Projects().GetByID(ctx, id); e != nil {
			return e
		}
	}
	return nil
}
