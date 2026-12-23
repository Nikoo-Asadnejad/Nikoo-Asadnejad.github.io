package postgres

import (
	"context"
	projectview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func (r Reader) ResumeProjects(ctx context.Context) ([]projectview.Project, error) {
	id, e := r.resumeID(ctx)
	if e != nil {
		return nil, translate(e)
	}
	db := r.DB.WithContext(ctx)
	var rows []ProjectRow
	e = db.Table("projects").Select("projects.*").Joins("JOIN resume_projects rp ON rp.project_id=projects.id").Where("rp.resume_id = ? AND projects.status = ?", id, s.Published).Order("rp.position,projects.id").Scan(&rows).Error
	if e != nil {
		return nil, translate(e)
	}
	v, e := projectDTO(db, rows)
	return v, translate(e)
}
