package integration

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	authapp "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry"
	projectusecase "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	resumeapp "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/language"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/seed"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	q "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/link"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/project"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	authinfra "github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/cache"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/config"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/markdown"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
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
	verifyContactsAndResumeAdmin(t, store, fixture)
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
	x := project.Project{Root: s.NewRoot(testutil.NewID()), Ordering: s.Ordering{DisplayOrder: 0}, Slug: "integration-" + s.NewToken(), Title: "Integration sample", RepositoryURL: "https://example.com", Description: "Test fixture", SkillIDs: []s.ID{fixture.Skills[0].ID}, Type: s.Featured, Status: s.Draft}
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
	i := inquiry.SubmitCommand{Name: "Integration", Email: "test@example.com", Subject: "Test", Message: "This is a test contact message.", IdempotencyKey: s.NewToken()}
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

func verifyContactsAndResumeAdmin(t *testing.T, store postgres.Store, fixture seed.Content) {
	t.Helper()
	ctx := security.WithActor(context.Background(), security.Actor{ID: testutil.NewID(), Permissions: []string{"resume.read", "resume.update"}})
	tx := command.Transaction{UOW: store}
	references, e := (resumeapp.GetReferencesHandler{UOW: store}).Handle(ctx)
	if e != nil {
		t.Fatal(e)
	}
	cid, lid := testutil.NewID(), testutil.NewID()
	e = store.Within(ctx, func(w ports.Work) error {
		if e := w.Links().Add(ctx, &link.Link{Root: s.NewRoot(lid), Title: "Test", URL: "https://example.com"}); e != nil {
			return e
		}
		return w.Contacts().Add(ctx, &contact.Contact{Root: s.NewRoot(cid), Email: "test@example.com", LinkIDs: []s.ID{lid}})
	})
	if e != nil {
		t.Fatal(e)
	}
	v, e := (resumeapp.PatchContactsHandler{Transaction: tx}).Handle(ctx, resumeapp.PatchContactsCommand{Add: []s.ID{cid}}, references.ResumeVersion)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Within(ctx, func(w ports.Work) error { return w.Contacts().Delete(ctx, cid, 1) }); !errors.Is(e, s.ErrConflict) {
		t.Fatal("deleted referenced contact", e)
	}
	if e = store.Within(ctx, func(w ports.Work) error { return w.Links().Delete(ctx, lid, 1) }); !errors.Is(e, s.ErrConflict) {
		t.Fatal("deleted referenced link", e)
	}
	created, e := (language.CreateHandler{Transaction: tx}).Handle(ctx, language.Fields{Name: "Integration test", Proficiency: "Basic"}, v)
	if e != nil {
		t.Fatal(e)
	}
	v = created.ResumeVersion
	if _, e = (resumeapp.PatchContactsHandler{Transaction: tx}).Handle(ctx, resumeapp.PatchContactsCommand{Remove: []s.ID{cid}}, v-1); !errors.Is(e, s.ErrConflict) {
		t.Fatal("stale selection changed", e)
	}
	v, e = (language.DeleteHandler{Transaction: tx}).Handle(ctx, created.Item.ID, v)
	if e != nil {
		t.Fatal(e)
	}
	v, e = (resumeapp.PatchContactsHandler{Transaction: tx}).Handle(ctx, resumeapp.PatchContactsCommand{Remove: []s.ID{cid}}, v)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Within(ctx, func(w ports.Work) error {
		if e := w.Contacts().Delete(ctx, cid, 1); e != nil {
			return e
		}
		return w.Links().Delete(ctx, lid, 1)
	}); e != nil {
		t.Fatal(e)
	}
	// Resume deletion must preserve independent roots. Roll back so subsequent fixture checks remain valid.
	rollback := errors.New("rollback test delete")
	e = store.Within(ctx, func(w ports.Work) error {
		current, e := w.Resumes().Get(ctx)
		if e != nil {
			return e
		}
		if e = w.Resumes().Delete(ctx, current.ID, current.Version); e != nil {
			return e
		}
		if _, e = w.Contacts().GetByID(ctx, fixture.Contacts[0].ID); e != nil {
			return e
		}
		if _, e = w.Links().GetByID(ctx, fixture.Links[0].ID); e != nil {
			return e
		}
		return rollback
	})
	if !errors.Is(e, rollback) {
		t.Fatal("Resume deletion affected independent roots", e)
	}
}
func TestAdminSessionRevocation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("dedicated PostgreSQL required")
	}
	ctx := context.Background()
	migration, e := migrate.New("file://../../migrations", url)
	if e != nil {
		t.Fatal(e)
	}
	e = migration.Up()
	migration.Close()
	if e != nil && !errors.Is(e, migrate.ErrNoChange) {
		t.Fatal(e)
	}
	db, e := config.Open(config.Config{DatabaseURL: url, DBMaxConnections: 2})
	if e != nil {
		t.Fatal(e)
	}
	sql, e := db.DB()
	if e != nil {
		t.Fatal(e)
	}
	defer sql.Close()
	store := postgres.AuthStore{DB: db}
	hash, e := (authinfra.Passwords{}).Hash(" integration password ")
	if e != nil {
		t.Fatal(e)
	}
	id := testutil.NewID()
	u := postgres.UserRow{Base: postgres.Base{ID: id, Version: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}, Username: "test-" + id.String(), NormalizedUsername: "test-" + id.String(), PasswordHash: hash, Active: true, AuthVersion: 1}
	if e = db.Create(&u).Error; e != nil {
		t.Fatal(e)
	}
	defer db.Delete(&u)
	session := authapp.Session{ID: testutil.NewID(), UserID: id, AuthVersion: 1, ExpiresAt: time.Now().Add(time.Minute)}
	if e = store.CreateSession(ctx, session); e != nil {
		t.Fatal(e)
	}
	claims := authapp.Claims{UserID: id, SessionID: session.ID, AuthVersion: 1, ExpiresAt: session.ExpiresAt}
	if _, e = store.SessionActor(ctx, claims); e != nil {
		t.Fatal(e)
	}
	if e = store.RevokeSession(ctx, session.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = store.SessionActor(ctx, claims); !errors.Is(e, s.ErrUnauthorized) {
		t.Fatal("revoked session accepted", e)
	}
}

func TestRefreshRotationRejectsReplay(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("dedicated PostgreSQL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	migration, e := migrate.New("file://../../migrations", url)
	if e != nil {
		t.Fatal(e)
	}
	e = migration.Up()
	migration.Close()
	if e != nil && !errors.Is(e, migrate.ErrNoChange) {
		t.Fatal(e)
	}
	db, e := config.Open(config.Config{DatabaseURL: url, DBMaxConnections: 3})
	if e != nil {
		t.Fatal(e)
	}
	sql, e := db.DB()
	if e != nil {
		t.Fatal(e)
	}
	defer sql.Close()
	id := testutil.NewID()
	u := postgres.UserRow{Base: postgres.Base{ID: id, Version: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}, Username: "rotation-" + id.String(), NormalizedUsername: "rotation-" + id.String(), PasswordHash: "test-only-verifier", Active: true, AuthVersion: 1}
	if e = db.Create(&u).Error; e != nil {
		t.Fatal(e)
	}
	defer db.Delete(&u)
	raw, hash, e := authapp.NewRefresh()
	if e != nil {
		t.Fatal(e)
	}
	session := authapp.Session{ID: testutil.NewID(), UserID: id, AuthVersion: 1, ExpiresAt: time.Now().Add(time.Hour), RefreshHash: hash}
	store := postgres.AuthStore{DB: db}
	if e = store.CreateSession(ctx, session); e != nil {
		t.Fatal(e)
	}
	_, nextHash, e := authapp.NewRefresh()
	if e != nil {
		t.Fatal(e)
	}
	claims, e := store.RotateRefresh(ctx, hash, nextHash)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = store.SessionActor(ctx, claims); e != nil {
		t.Fatal(e)
	}
	if _, e = store.RotateRefresh(ctx, hash, authapp.RefreshHash(raw+"replay")); !errors.Is(e, s.ErrUnauthorized) {
		t.Fatal("consumed token replay accepted", e)
	}
	if _, e = store.SessionActor(ctx, claims); !errors.Is(e, s.ErrUnauthorized) {
		t.Fatal("replay did not revoke session", e)
	}
	if _, e = store.RotateRefresh(ctx, nextHash, authapp.RefreshHash("another")); !errors.Is(e, s.ErrUnauthorized) {
		t.Fatal("revoked family rotated", e)
	}
}
