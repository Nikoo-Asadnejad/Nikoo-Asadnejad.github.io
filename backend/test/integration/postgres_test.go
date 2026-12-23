package integration

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry"
	projectusecase "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/seed"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	q "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/project"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/cache"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/markdown"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/redis/go-redis/v9"
	"os"
	"testing"
	"time"
)

func TestPhase2Integration(t *testing.T) {
	url, redisURL := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_REDIS_URL")
	if url == "" || redisURL == "" {
		t.Skip("dedicated PostgreSQL and Redis required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	m, e := migrate.New("file://../../migrations", url)
	if e != nil {
		t.Fatal(e)
	}
	e = m.Up()
	m.Close()
	if e != nil && !errors.Is(e, migrate.ErrNoChange) {
		t.Fatal(e)
	}
	db, e := config.Open(config.Config{DatabaseURL: url, DBMaxConnections: 5})
	if e != nil {
		t.Fatal(e)
	}
	sql, e := db.DB()
	if e != nil {
		t.Fatal(e)
	}
	defer sql.Close()
	store := postgres.Store{DB: db}
	opt, e := redis.ParseURL(redisURL)
	if e != nil {
		t.Fatal(e)
	}
	client := redis.NewClient(opt)
	defer client.Close()
	rc := cache.Redis{Client: client}
	if e = rc.Ping(ctx); e != nil {
		t.Fatal(e)
	}
	seedHandler := seed.ImportHandler{UOW: store}
	projectHandler := projectusecase.SaveHandler{Transaction: command.Transaction{UOW: store}}
	inquiryHandler := inquiry.SubmitHandler{UOW: store}
	b, e := os.ReadFile("../../seed/content.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture seed.Content
	if e = json.Unmarshal(b, &fixture); e != nil {
		t.Fatal(e)
	}
	if e = seedHandler.Handle(ctx, fixture); e != nil {
		t.Fatal(e)
	}
	if e = seedHandler.Handle(ctx, fixture); e != nil {
		t.Fatal(e)
	}
	read := postgres.Reader{DB: db, Parser: markdown.Parser{}}
	filter := q.Filter{Page: 1, Limit: 100}
	p, e := read.Projects(ctx, filter, false)
	if e != nil || len(p.Items) < len(fixture.Projects) {
		t.Fatalf("projects: %d %v", len(p.Items), e)
	}
	for _, x := range p.Items {
		if len(x.Technologies) == 0 {
			t.Fatal("missing joined skills")
		}
	}
	if a, e := read.Articles(ctx, filter, true); e != nil || len(a.Items) == 0 {
		t.Fatalf("featured: %v", e)
	}
	if x, e := read.CheatSheet(ctx, "linux"); e != nil || x.CommandCount != 505 || x.SectionCount != 17 {
		t.Fatalf("sheet: %+v %v", x, e)
	}
	if _, e = read.GetProfile(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.GetProfileImage(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Highlights(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Summary(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Experiences(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Education(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Skills(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Languages(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.ResumeProjects(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Certificates(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Links(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = read.CV(ctx); e != nil {
		t.Fatal(e)
	}
	// New root and foreign-key validation, rollback, optimistic versions, public visibility.
	x := project.Project{Root: s.NewRoot(s.NewID()), Ordering: s.Ordering{DisplayOrder: 0}, Slug: "integration-" + string(s.NewID()), Title: "Integration sample", RepositoryURL: "https://example.com", Description: "Test fixture", SkillIDs: []s.ID{fixture.Skills[0].ID}, Type: s.Featured, Status: s.Draft}
	if e = projectHandler.Handle(ctx, &x, 0); e != nil {
		t.Fatal(e)
	}
	defer func() {
		_ = store.Within(context.Background(), func(w ports.Work) error {
			v, e := w.Projects().GetByID(context.Background(), x.ID)
			if e != nil {
				return e
			}
			return w.Projects().Delete(context.Background(), v.ID, v.Version)
		})
	}()
	if _, e = read.Project(ctx, x.Slug); !errors.Is(e, s.ErrNotFound) {
		t.Fatalf("draft visible: %v", e)
	}
	if e = x.Publish(); e != nil {
		t.Fatal(e)
	}
	if e = projectHandler.Handle(ctx, &x, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = read.Project(ctx, x.Slug); e != nil {
		t.Fatal(e)
	}
	if e = projectHandler.Handle(ctx, &x, 1); !errors.Is(e, s.ErrConflict) {
		t.Fatalf("stale update: %v", e)
	}
	sentinel := errors.New("rollback")
	if e = store.Within(ctx, func(w ports.Work) error {
		v, e := w.Projects().GetByID(ctx, x.ID)
		if e != nil {
			return e
		}
		v.Title = "rolled back"
		if e = w.Projects().Save(ctx, v, v.Version); e != nil {
			return e
		}
		return sentinel
	}); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
	if v, e := read.Project(ctx, x.Slug); e != nil || v.Title != "Integration sample" {
		t.Fatalf("rollback: %v %v", v, e)
	}
	// Redis generation is independent from DB and durable invalidation job exists.
	before, e := rc.Generation(ctx)
	if e != nil {
		t.Fatal(e)
	}
	job, e := store.Claim(ctx, "cache_invalidation_jobs")
	if e != nil || job == nil {
		t.Fatalf("missing invalidation job: %v", e)
	}
	if e = rc.Invalidate(ctx); e != nil {
		t.Fatal(e)
	}
	if e = store.Finish(ctx, "cache_invalidation_jobs", job, true); e != nil {
		t.Fatal(e)
	}
	after, e := rc.Generation(ctx)
	if e != nil || after == before {
		t.Fatal("generation did not change", e)
	}
	i := inquiry.SubmitCommand{Name: "Integration", Email: "test@example.com", Subject: "Test", Message: "This is a test contact message.", IdempotencyKey: string(s.NewID())}
	id, e := inquiryHandler.Handle(ctx, i)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		_ = store.Within(context.Background(), func(w ports.Work) error { return w.Inquiries().Delete(context.Background(), id, 1) })
	}()
	again, e := inquiryHandler.Handle(ctx, i)
	if e != nil || again != id {
		t.Fatal("duplicate inquiry", e)
	}
	i.Message = "Different test contact message."
	if _, e = inquiryHandler.Handle(ctx, i); !errors.Is(e, s.ErrConflict) {
		t.Fatalf("expected idempotency conflict: %v", e)
	}
	var count int64
	if e = db.Table("notification_jobs").Where("inquiry_id = ?", id).Count(&count).Error; e != nil || count != 1 {
		t.Fatalf("notification count %d %v", count, e)
	}
}
