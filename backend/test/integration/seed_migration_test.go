package integration

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
)

func TestPortfolioSeedMigration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("dedicated PostgreSQL required")
	}
	db, err := config.Open(config.Config{DatabaseURL: url, DBMaxConnections: 2})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	files, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	const seedPath = "../../migrations/000008_seed_portfolio_content.up.sql"
	migration, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatal(err)
	}

	// Each scenario runs in an isolated schema and rolls back even on failure.
	setup := func(t *testing.T) *sql.Tx {
		t.Helper()
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tx.Rollback() })
		exec := func(statement string) {
			t.Helper()
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
		exec("CREATE SCHEMA portfolio_seed_migration_test")
		exec("SET LOCAL search_path TO portfolio_seed_migration_test")
		for _, path := range files {
			if path >= seedPath {
				break
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			exec(string(data))
		}
		return tx
	}
	apply := func(t *testing.T, tx *sql.Tx) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, string(migration)); err != nil {
			t.Fatal(err)
		}
	}
	count := func(t *testing.T, tx *sql.Tx, table string, want int) {
		t.Helper()
		var actual int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&actual); err != nil || actual != want {
			t.Fatalf("%s: got %d, want %d, error %v", table, actual, want, err)
		}
	}
	t.Run("fresh and repeated", func(t *testing.T) {
		tx := setup(t)
		apply(t, tx)
		apply(t, tx)
		for table, want := range map[string]int{
			"profiles": 1, "resumes": 1, "links": 4, "contacts": 1,
			"skills": 112, "projects": 17, "articles": 32,
			"cheat_sheets": 4, "resume_experiences": 3,
			"resume_education": 2, "resume_courses": 6,
			"resume_languages": 2, "resume_skill_groups": 8,
			"resume_projects": 7, "resume_link_refs": 4,
			"resume_contacts": 1, "users": 0, "inquiries": 0,
			"cache_invalidation_jobs": 3, // two schema migrations and one seed
		} {
			count(t, tx, table, want)
		}
		var hours int
		if err := tx.QueryRowContext(ctx, "SELECT duration_hours FROM resume_courses WHERE title = 'ASP.NET Core'").Scan(&hours); err != nil || hours != 140 {
			t.Fatalf("CV certification: %d %v", hours, err)
		}
		var firstLink string
		if err := tx.QueryRowContext(ctx, "SELECT l.title FROM resume_link_refs r JOIN links l ON l.id=r.target_id ORDER BY r.position LIMIT 1").Scan(&firstLink); err != nil || firstLink != "Portfolio" {
			t.Fatalf("CV link order: %s %v", firstLink, err)
		}
	})
	t.Run("preserve populated aggregates", func(t *testing.T) {
		tx := setup(t)
		if _, err := tx.ExecContext(ctx, `INSERT INTO skills(id, version, created_at, updated_at, name, normalized_name, icon_key)
			VALUES ('00000000-0000-4000-8000-000000000001', 2, now(), now(), 'Custom skill', 'custom skill', '');
			INSERT INTO profiles(id, version, created_at, updated_at, name, localized_name, title, summary, location, image)
			VALUES ('00000000-0000-4000-8000-000000000002', 5, now(), now(), 'Custom profile', '', 'Custom title', 'Custom summary', '', '{}');`); err != nil {
			t.Fatal(err)
		}
		apply(t, tx)
		apply(t, tx)
		count(t, tx, "skills", 1)
		count(t, tx, "profiles", 1)
		count(t, tx, "profile_links", 0)
		count(t, tx, "project_skills", 0)
		count(t, tx, "resume_skill_group_skills", 0)
		count(t, tx, "resumes", 1)
		count(t, tx, "projects", 17)
		var name string
		var version int
		if err := tx.QueryRowContext(ctx, "SELECT name, version FROM profiles").Scan(&name, &version); err != nil || name != "Custom profile" || version != 5 {
			t.Fatalf("profile changed: %s %d %v", name, version, err)
		}
	})
}
