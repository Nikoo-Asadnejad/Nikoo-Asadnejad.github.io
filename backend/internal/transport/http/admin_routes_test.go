package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminReferencesRequireBearerAndVersion(t *testing.T) {
	calls := 0
	config := Config{Auth: AuthEndpoints{Authenticate: func(ctx context.Context, raw string) (security.Actor, error) {
		if raw != "valid" {
			return security.Actor{}, s.ErrUnauthorized
		}
		return security.Actor{ID: testutil.NewID(), Permissions: []string{"resume.update"}}, nil
	}}, Admin: AdminEndpoints{PatchContacts: func(ctx context.Context, in resume.PatchContactsCommand, version int64) (int64, error) {
		if e := security.Require(ctx, "resume.update"); e != nil {
			return 0, e
		}
		calls++
		return version + 1, nil
	}}}
	handler := New(config)
	for _, tc := range []struct {
		token, version, body string
		status               int
	}{{"", "", `{"add":[]}`, 401}, {"invalid", "", `{"add":[]}`, 401}, {"valid", "", `{"add":[]}`, 428}, {"valid", `"1"`, `{"unknown":true}`, 400}, {"valid", `"1"`, `{"add":[]}`, 200}} {
		r := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/resume/contacts", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		if tc.token != "" {
			r.Header.Set("Authorization", "Bearer "+tc.token)
		}
		r.Header.Set("If-Match", tc.version)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("%d expected %d: %s", w.Code, tc.status, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("admin response publicly cacheable")
		}
	}
	if calls != 1 {
		t.Fatalf("unauthorized/invalid requests reached usecase: %d", calls)
	}
}
func TestAdminOriginRestrictionIncludesPatch(t *testing.T) {
	handler := New(Config{AllowedOrigins: []string{"https://admin.example.com"}})
	r := httptest.NewRequest("PATCH", "/api/v1/admin/resume/contacts", strings.NewReader(`{}`))
	r.Header.Set("Origin", "https://evil.example.com")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
