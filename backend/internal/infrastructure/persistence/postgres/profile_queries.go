package postgres

import (
	"context"
	profileview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	skillview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) GetProfile(ctx context.Context) (profileview.Profile, error) {
	var m ProfileRow
	e := r.DB.WithContext(ctx).First(&m).Error
	var contact ContactRow
	if e == nil {
		q := r.DB.WithContext(ctx).Table("contacts c").Select("c.*").Joins("JOIN resume_contacts ref ON ref.target_id = c.id").Order("ref.position, c.id").Limit(1).Scan(&contact)
		if q.Error != nil {
			return profileview.Profile{}, translate(q.Error)
		}
	}
	return profileview.Profile{Name: m.Name, LocalizedName: m.LocalizedName, Title: m.Title, Summary: m.Summary, Image: image(m.Image.ValueData), Email: contact.Email, Phone: contact.Phone, Location: m.Location}, translate(e)
}

func (r Reader) GetProfileImage(ctx context.Context) (readmodel.Image, error) {
	var m ProfileRow
	e := r.DB.WithContext(ctx).Select("id,image").First(&m).Error
	if e == nil && m.Image.ValueData.URL == "" {
		return readmodel.Image{}, s.ErrNotFound
	}
	return image(m.Image.ValueData), translate(e)
}

func (r Reader) Highlights(ctx context.Context) ([]skillview.Skill, error) {
	db := r.DB.WithContext(ctx)
	var m ProfileRow
	if e := db.Select("id").First(&m).Error; e != nil {
		return nil, translate(e)
	}
	a, _, e := memberDTO(db, "profile_highlight_skills", []s.ID{m.ID})
	return nonnil(a[m.ID]), translate(e)
}

var _ profileview.GetProfileReader = Reader{}
var _ profileview.GetImageReader = Reader{}
var _ profileview.GetHighlightsReader = Reader{}
