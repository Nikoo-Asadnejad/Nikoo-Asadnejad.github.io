package integration

import (
	"context"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"os"
	"testing"
	"time"

	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"github.com/golang-migrate/migrate/v4"
)

func TestAdminContentListsSearchAndPreserveAllProjectSkills(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("dedicated PostgreSQL required")
	}
	migration, err := migrate.New("file://../../migrations", url)
	if err != nil {
		t.Fatal(err)
	}
	err = migration.Up()
	migration.Close()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatal(err)
	}
	db, err := config.Open(config.Config{DatabaseURL: url, DBMaxConnections: 2})
	if err != nil {
		t.Fatal(err)
	}
	sql, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	base := func() postgres.Base {
		return postgres.Base{ID: testutil.NewID(), Version: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	}
	marker := "admin-reader-" + s.NewToken()
	skillIDs := []s.ID{}
	for i := 0; i < 3; i++ {
		row := postgres.SkillRow{Base: base(), Name: marker + string(rune('a'+i)), NormalizedName: marker + string(rune('a'+i)), IconKey: ""}
		if err := tx.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
		skillIDs = append(skillIDs, row.ID)
	}
	for i := 0; i < 2; i++ {
		row := postgres.ProjectRow{Base: base(), Slug: marker + string(rune('a'+i)), Title: marker, Description: "Literal 100%_ match", RepositoryURL: "https://example.com", Type: s.Normal, Status: s.Draft, DisplayOrder: i}
		if err := tx.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
		for position, id := range skillIDs {
			member := postgres.Membership{OwnerID: row.ID, SkillID: id, Position: position}
			if err := tx.Table("project_skills").Create(&member).Error; err != nil {
				t.Fatal(err)
			}
		}
		article := postgres.ArticleRow{Base: base(), ContentLanguage: "en", Slug: marker + string(rune('a'+i)), Title: marker, Description: "Literal 100%_ match", Type: s.Normal, Status: s.Draft}
		if err := tx.Create(&article).Error; err != nil {
			t.Fatal(err)
		}
	}
	reader := postgres.Reader{DB: tx}
	for page := 1; page <= 2; page++ {
		result, err := reader.AdminProjects(context.Background(), query.Filter{Page: page, Limit: 1, Search: marker})
		if err != nil {
			t.Fatal(err)
		}
		if result.Total != 2 || len(result.Items) != 1 || len(result.Items[0].SkillIDs) != 3 {
			t.Fatalf("project page %d lost records or skills: %+v", page, result)
		}
		articles, err := reader.AdminArticles(context.Background(), query.Filter{Page: page, Limit: 1, Search: marker})
		if err != nil || articles.Total != 2 || len(articles.Items) != 1 {
			t.Fatalf("article page %d: %+v %v", page, articles, err)
		}
	}
	projects, err := reader.AdminProjects(context.Background(), query.Filter{Page: 1, Limit: 100, Search: "100%_"})
	if err != nil || projects.Total != 2 {
		t.Fatalf("literal wildcard search: %+v %v", projects, err)
	}
}
