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
	return profileview.Profile{Name: m.Name, LocalizedName: m.LocalizedName, Title: m.Title, Summary: m.Summary, Image: image(m.Image.ValueData), Email: m.Email, Phone: m.Phone, Location: m.Location}, translate(e)
}

func (r Reader) GetProfileImage(ctx context.Context) (readmodel.Image, error) {
	var m ProfileRow
	e := r.DB.WithContext(ctx).Select("id,image").First(&m).Error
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
