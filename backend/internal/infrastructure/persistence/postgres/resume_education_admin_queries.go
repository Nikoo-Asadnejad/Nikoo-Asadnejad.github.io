package postgres

import (
	"context"
	view "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/education"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

func (r Reader) ListEducationAdmin(ctx context.Context) (view.ListResult, error) {
	out := view.ListResult{Items: []view.Item{}}
	e := adminResumeRead(ctx, r, func(db *gorm.DB, parent ResumeRow) error {
		out.ResumeVersion = parent.Version
		rows, e := childrenRows[EducationRow](db, parent.ID)
		if e != nil {
			return e
		}
		for _, x := range rows {
			out.Items = append(out.Items, view.FromEntity(fromEducation(x)))
		}
		return nil
	})
	return out, e
}
func (r Reader) GetEducationAdmin(ctx context.Context, id s.ID) (view.Result, error) {
	var out view.Result
	e := adminResumeRead(ctx, r, func(db *gorm.DB, parent ResumeRow) error {
		var row EducationRow
		if e := db.Where("resume_id = ? AND id = ?", parent.ID, id).First(&row).Error; e != nil {
			return e
		}
		out = view.Result{ResumeVersion: parent.Version, Item: view.FromEntity(fromEducation(row))}
		return nil
	})
	return out, e
}
