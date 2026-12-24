package security

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
)

func Grant(ctx context.Context, codes []string) error {
	a, e := Current(ctx)
	if e != nil {
		return e
	}
	allowed := map[string]bool{}
	for _, p := range a.Permissions {
		allowed[p] = true
	}
	seen := map[string]bool{}
	for _, p := range codes {
		if seen[p] || !allowed[p] {
			return s.ErrForbidden
		}
		seen[p] = true
		if !a.IsOwner && (strings.HasPrefix(p, "users.") || strings.HasPrefix(p, "roles.")) {
			return s.ErrForbidden
		}
	}
	return nil
}
