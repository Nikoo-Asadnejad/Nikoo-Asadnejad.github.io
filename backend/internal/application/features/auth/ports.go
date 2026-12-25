package auth

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"time"
)

type Claims struct {
	UserID, SessionID s.ID
	AuthVersion       int64
	ExpiresAt         time.Time
}
type Tokens interface {
	Issue(Claims) (string, error)
	Verify(string) (Claims, error)
}
type Passwords interface {
	Verify(encoded, password string) bool
}
type Session struct {
	RefreshHash string
	ID, UserID  s.ID
	AuthVersion int64
	ExpiresAt   time.Time
}
type Store interface {
	NextID(context.Context) (s.ID, error)
	FindUser(context.Context, string) (*user.User, error)
	CreateSession(context.Context, Session) error
	SessionActor(context.Context, Claims) (security.Actor, error)
	RevokeSession(context.Context, s.ID) error
}
