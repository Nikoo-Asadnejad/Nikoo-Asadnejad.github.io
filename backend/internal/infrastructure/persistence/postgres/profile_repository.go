package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/profile"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type ProfileRow struct {
	Base
	Name          string
	LocalizedName string
	Title         string
	Summary       string
	Email         string
	Phone         string
	Location      string
	Image         JSON[s.ImageReference]
}

func (ProfileRow) TableName() string { return "profiles" }

func toProfile(x *profile.Profile) ProfileRow {
	return ProfileRow{Base: base(x.Root), Name: x.Name, LocalizedName: x.LocalizedName, Title: x.Title, Summary: x.Summary, Email: x.Email, Phone: x.Phone, Location: x.Location, Image: JSON[s.ImageReference]{x.Image}}
}

func fromProfile(m ProfileRow) *profile.Profile {
	return &profile.Profile{Root: root(m.Base), Name: m.Name, LocalizedName: m.LocalizedName, Title: m.Title, Summary: m.Summary, Email: m.Email, Phone: m.Phone, Location: m.Location, Image: m.Image.ValueData}
}

func (w Work) Profiles() profile.Repository {
	return repository[profile.Profile, ProfileRow]{w.DB, toProfile, fromProfile, func(x *profile.Profile) error { return x.Validate() }, func(db *gorm.DB, x *profile.Profile, id s.ID) error {
		m, e := getMembers(db, "profile_highlight_skills", id)
		x.HighlightSkillIDs = ids(m)
		return e
	}, func(db *gorm.DB, x *profile.Profile, id s.ID) error {
		return setMembers(db, "profile_highlight_skills", id, x.HighlightSkillIDs, nil)
	}, func(x *profile.Profile) s.ID { return x.ID }}
}
