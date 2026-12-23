package postgres

import (
	cheatview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
	"strings"
)

type Reader struct {
	DB     *gorm.DB
	Parser cheatview.MarkdownParser
}

func nonnil[T any](r []T) []T {
	if r == nil {
		return []T{}
	}
	return r
}

func image(x s.ImageReference) readmodel.Image {
	return readmodel.Image{URL: x.URL, AltText: x.AltText, Width: x.Width, Height: x.Height}
}

func list[T any](db *gorm.DB, f query.Filter, featured bool) ([]T, int64, error) {
	var count int64
	var rows []T
	db = db.Model(new(T)).Where("status = ?", s.Published)
	if featured {
		db = db.Where("type = ?", s.Featured)
	}
	if f.Search != "" {
		pattern := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(f.Search) + "%"
		db = db.Where("title ILIKE ? OR description ILIKE ?", pattern, pattern)
	}
	if e := db.Count(&count).Error; e != nil {
		return nil, 0, e
	}
	order := "display_order,id"
	if featured {
		order = "COALESCE(featured_order,display_order),id"
	}
	e := db.Order(order).Offset((f.Page - 1) * f.Limit).Limit(f.Limit).Find(&rows).Error
	return rows, count, e
}
