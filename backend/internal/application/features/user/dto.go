package user

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
)

type Item struct {
	ID                 s.ID   `json:"id"`
	Version            int64  `json:"version"`
	Username           string `json:"username"`
	DisplayName        string `json:"displayName"`
	Email              string `json:"email"`
	Status             string `json:"status"`
	RoleIDs            []s.ID `json:"roleIds"`
	MustChangePassword bool   `json:"mustChangePassword"`
}
type Fields struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Status      string `json:"status"`
}
type CreateCommand struct {
	Fields
	Password string `json:"password"`
	RoleIDs  []s.ID `json:"roleIds"`
}
type Hasher interface{ Hash(string) (string, error) }

func FromEntity(x *domain.User) Item {
	status := "Disabled"
	if x.Active {
		status = "Active"
	}
	if x.Deleted {
		status = "Deleted"
	}
	return Item{ID: x.ID, Version: x.Version, Username: x.Username, DisplayName: x.DisplayName, Email: x.Email, Status: status, RoleIDs: append([]s.ID{}, x.RoleIDs...), MustChangePassword: x.MustChangePassword}
}
func (x Fields) apply(u *domain.User) error {
	if x.Status != "Active" && x.Status != "Disabled" {
		return s.Invalid("status must be Active or Disabled")
	}
	if u.Deleted {
		return s.ErrConflict
	}
	u.Username = x.Username
	u.NormalizedUsername = domain.Normalize(x.Username)
	u.DisplayName = x.DisplayName
	u.Email = x.Email
	u.Active = x.Status == "Active"
	return nil
}
