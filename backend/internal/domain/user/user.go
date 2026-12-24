package user

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/mail"
	"regexp"
	"strings"
)

type User struct {
	DisplayName, Email          string
	Deleted, MustChangePassword bool
	s.Root
	Username, NormalizedUsername, PasswordHash string
	Active                                     bool
	AuthVersion                                int64
	RoleIDs                                    []s.ID
}

func (x User) Validate() error {
	if e := x.Root.Validate(); e != nil {
		return e
	}
	if len(x.DisplayName) > 160 || x.Deleted && x.Active {
		return s.Invalid("invalid user state")
	}
	if x.Email != "" {
		a, e := mail.ParseAddress(x.Email)
		if e != nil || a.Address != x.Email || len(x.Email) > 254 {
			return s.Invalid("invalid email")
		}
	}
	if !ValidUsername(x.Username) || x.NormalizedUsername != Normalize(x.Username) || x.PasswordHash == "" || x.AuthVersion < 1 || !s.UniqueIDs(x.RoleIDs) {
		return s.Invalid("invalid user")
	}
	return nil
}

var username = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,64}$`)

func Normalize(x string) string   { return strings.ToLower(strings.TrimSpace(x)) }
func ValidUsername(x string) bool { return username.MatchString(x) }

type Repository interface {
	GetByID(context.Context, s.ID) (*User, error)
	Add(context.Context, *User) error
	Save(context.Context, *User, int64) error
	Delete(context.Context, s.ID, int64) error
}
