package httpapi

import (
	"context"
	"expvar"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/health"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	Operations      OperationsEndpoints
	RecordRejection func(context.Context, int)
	Focused         FocusedEndpoints
	Account         AccountEndpoints
	Identity        IdentityEndpoints
	ResumeSections  ResumeSectionEndpoints
	ContentAdmin    ContentAdminEndpoints
	Admin           AdminEndpoints
	Auth            AuthEndpoints
	Profile         ProfileEndpoints
	Project         ProjectEndpoints
	Article         ArticleEndpoints
	CheatSheet      CheatSheetEndpoints
	Resume          ResumeEndpoints
	SubmitInquiry   func(context.Context, inquiry.SubmitCommand) (s.ID, error)
	Ready           func(context.Context) health.Readiness
	AllowedOrigins  []string
	Log             *slog.Logger
	Timeout         time.Duration
}
type requestKey struct{}
type rejectionKey struct{}

var requests = expvar.NewInt("portfolio_http_requests_total")
var failures = expvar.NewInt("portfolio_http_errors_total")

func New(c Config) http.Handler {
	if c.Log == nil {
		c.Log = slog.Default()
	}
	if c.Timeout <= 0 {
		c.Timeout = 10 * time.Second
	}
	mux := http.NewServeMux()
	prefix := "/api/v1"
	c.Profile.register(mux, prefix)
	c.Project.register(mux, prefix)
	c.Article.register(mux, prefix)
	c.CheatSheet.register(mux, prefix)
	c.Resume.register(mux, prefix)
	c.ResumeSections.register(mux, prefix+"/admin")
	c.ContentAdmin.register(mux, prefix+"/admin")
	c.Operations.register(mux, prefix+"/admin")
	c.Focused.register(mux, prefix+"/admin")
	c.Account.register(mux, prefix+"/admin")
	c.Identity.register(mux, prefix+"/admin")
	c.Admin.register(mux, prefix+"/admin")
	c.Auth.register(mux, prefix+"/admin")
	registerInquiry(mux, prefix, c.SubmitInquiry)
	registerHealth(mux, c.Ready)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requests.Add(1)
		id := s.NewToken()
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), requestKey{}, id), c.Timeout)
		defer cancel()
		ctx = context.WithValue(ctx, rejectionKey{}, c.RecordRejection)
		r = r.WithContext(ctx)
		defer func() {
			if recover() != nil {
				c.Log.Error("request panic", "request_id", id)
				fail(w, r, 500, "internal_error", "Internal server error")
			}
			c.Log.Info("http request", "method", r.Method, "route", r.Pattern, "duration_ms", time.Since(start).Milliseconds(), "request_id", id)
		}()
		origin := r.Header.Get("Origin")
		if origin != "" {
			allowed := false
			for _, a := range c.AllowedOrigins {
				if a == origin {
					allowed = true
					break
				}
			}
			if allowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				if strings.HasPrefix(r.URL.Path, "/api/v1/admin/") {
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, If-None-Match, Authorization, If-Match, X-CSRF-Token")
				w.Header().Set("Access-Control-Expose-Headers", "ETag, X-Request-ID")
			} else if r.Method != "GET" && r.Method != "HEAD" {
				fail(w, r, 403, "forbidden", "Origin not allowed")
				return
			}
		}
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		_, pattern := mux.Handler(r)
		if pattern == "" { // ServeMux supplies correct 405/Allow for a known path.
			if r.Method == "GET" || r.Method == "POST" {
				fail(w, r, 404, "not_found", "Resource not found")
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, prefix+"/admin/") {
			var target s.ID
			for _, part := range strings.Split(r.URL.Path, "/") {
				if s.ParseID(part).Valid() {
					target = s.ParseID(part)
				}
			}
			r = r.WithContext(security.WithOperation(r.Context(), security.Operation{RequestID: id, Action: r.Method + " " + pattern, TargetID: target}))
			w.Header().Set("Cache-Control", "no-store")
			publicAuth := r.URL.Path == prefix+"/admin/auth/login" || r.URL.Path == prefix+"/admin/auth/csrf" || r.URL.Path == prefix+"/admin/auth/refresh" || (r.URL.Path == prefix+"/admin/auth/logout" && c.Auth.CookieLogout != nil)
			if !publicAuth {
				var ok bool
				r, ok = c.Auth.authenticate(w, r)
				if !ok {
					return
				}
			}
		}
		mux.ServeHTTP(w, r)
	})
}
