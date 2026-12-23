package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	q "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
	"net/http/httptest"
	"testing"
)

type readerStub struct {
	featured bool
}

func (r *readerStub) Projects(_ context.Context, f q.Filter, featured bool) (q.Page[project.Project], error) {
	r.featured = featured
	return q.Page[project.Project]{Items: []project.Project{}, Page: f.Page, Limit: f.Limit}, nil
}
func (r *readerStub) Project(_ context.Context, slug string) (project.Project, error) {
	return project.Project{}, s.ErrNotFound
}
func TestPublicRoutes(t *testing.T) {
	r := &readerStub{}
	h := New(Config{Project: ProjectEndpoints{List: (project.ListProjectsHandler{Reader: r}).Handle, Featured: (project.ListFeaturedHandler{Reader: r}).Handle, Get: (project.GetProjectHandler{Reader: r}).Handle}})
	test := func(path string, status int) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != status {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	test("/api/v1/projects/featured", 200)
	if !r.featured {
		t.Fatal("featured route did not resolve")
	}
	test("/api/v1/projects?limit=101", 400)
	test("/api/v1/projects/does-not-exist", 404)
	test("/api/v1/admin/projects", 404)
	test("/health/live", 200)
}

func TestPublicResponseKeepsConditionalHTTPBehavior(t *testing.T) {
	r := &readerStub{}
	h := New(Config{Project: ProjectEndpoints{List: (project.ListProjectsHandler{Reader: r}).Handle}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil))
	if first.Code != 200 || first.Header().Get("ETag") == "" || first.Header().Get("Cache-Control") != "public, max-age=30, must-revalidate" {
		t.Fatalf("unexpected public response: %d %v", first.Code, first.Header())
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, req)
	if second.Code != 304 || second.Body.Len() != 0 {
		t.Fatalf("conditional response: %d %s", second.Code, second.Body.String())
	}
}
