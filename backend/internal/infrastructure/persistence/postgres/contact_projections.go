package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) ProfileLinks(ctx context.Context) ([]view.Link, error) {
	var p ProfileRow
	db := r.DB.WithContext(ctx)
	if e := db.Select("id").First(&p).Error; e != nil {
		return nil, translate(e)
	}
	var rows []struct {
		LinkRow
		DisplayOrder int
	}
	if e := db.Table("links l").Select("l.*,ref.position AS display_order").Joins("JOIN profile_links ref ON ref.target_id = l.id").Where("ref.owner_id = ?", p.ID).Order("ref.position,l.id").Scan(&rows).Error; e != nil {
		return nil, translate(e)
	}
	out := []view.Link{}
	for _, x := range rows {
		out = append(out, view.Link{ID: x.ID.String(), Title: x.Title, URL: x.URL, LogoURL: x.LogoURL, IconKey: x.IconKey, DisplayOrder: x.DisplayOrder})
	}
	return out, nil
}
func (r Reader) ResumeContacts(ctx context.Context) ([]view.Contact, error) {
	db := r.DB.WithContext(ctx)
	var parent ResumeRow
	if e := db.Select("id").First(&parent).Error; e != nil {
		return nil, translate(e)
	}
	var rows []ContactRow
	if e := db.Table("contacts c").Select("c.*").Joins("JOIN resume_contacts ref ON ref.target_id = c.id").Where("ref.owner_id = ?", parent.ID).Order("ref.position,c.id").Scan(&rows).Error; e != nil {
		return nil, translate(e)
	}
	out := []view.Contact{}
	ownerIDs := []s.ID{}
	for _, x := range rows {
		ownerIDs = append(ownerIDs, x.ID)
	}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	var links []struct {
		LinkRow
		OwnerID  s.ID
		Position int
	}
	if e := db.Table("links l").Select("l.*,ref.owner_id,ref.position").Joins("JOIN contact_links ref ON ref.target_id = l.id").Where("ref.owner_id IN ?", ownerIDs).Order("ref.position,l.id").Scan(&links).Error; e != nil {
		return nil, translate(e)
	}
	byOwner := map[s.ID][]view.Link{}
	for _, l := range links {
		byOwner[l.OwnerID] = append(byOwner[l.OwnerID], view.Link{ID: l.ID.String(), Title: l.Title, URL: l.URL, LogoURL: l.LogoURL, IconKey: l.IconKey, DisplayOrder: l.Position})
	}
	for _, x := range rows {
		ls := byOwner[x.ID]
		if ls == nil {
			ls = []view.Link{}
		}
		out = append(out, view.Contact{ID: x.ID.String(), Email: x.Email, Phone: x.Phone, Links: ls})
	}
	return out, nil
}
