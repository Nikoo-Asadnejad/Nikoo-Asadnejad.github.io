package postgres

import (
	"context"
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
	Location      string
	Image         JSON[s.ImageReference]
}

func (ProfileRow) TableName() string { return "profiles" }

func toProfile(x *profile.Profile) ProfileRow {
	return ProfileRow{Base: base(x.Root), Name: x.Name, LocalizedName: x.LocalizedName, Title: x.Title, Summary: x.Summary, Location: x.Location, Image: JSON[s.ImageReference]{x.Image}}
}

func fromProfile(m ProfileRow) *profile.Profile {
	return &profile.Profile{Root: root(m.Base), Name: m.Name, LocalizedName: m.LocalizedName, Title: m.Title, Summary: m.Summary, Location: m.Location, Image: m.Image.ValueData}
}

func (w Work) Profiles() profile.Repository {
	return profileRepository{repository[profile.Profile, ProfileRow]{w.DB, toProfile, fromProfile, func(x *profile.Profile) error { return x.Validate() }, func(db *gorm.DB, x *profile.Profile, id s.ID) error {
		m, e := getMembers(db, "profile_highlight_skills", id)
		x.HighlightSkillIDs = ids(m)
		if e != nil {
			return e
		}
		x.LinkIDs, e = loadReferences(db, "profile_links", id)
		return e
	}, func(db *gorm.DB, x *profile.Profile, id s.ID) error {
		if e := setMembers(db, "profile_highlight_skills", id, x.HighlightSkillIDs, nil); e != nil {
			return e
		}
		return saveReferences(db, "profile_links", id, x.LinkIDs)
	}, func(x *profile.Profile) s.ID { return x.ID }}}
}

type profileRepository struct {
	repository[profile.Profile, ProfileRow]
}

func (r profileRepository) Get(ctx context.Context) (*profile.Profile, error) {
	var m ProfileRow
	if e := r.db.WithContext(ctx).Select("id").First(&m).Error; e != nil {
		return nil, translate(e)
	}
	return r.GetByID(ctx, m.ID)
}
