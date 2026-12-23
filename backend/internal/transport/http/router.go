package httpapi

import (
	"context"
	"expvar"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/health"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"log/slog"
	"net/http"
	"time"
)

type Config struct {
	Profile        ProfileEndpoints
	Project        ProjectEndpoints
	Article        ArticleEndpoints
	CheatSheet     CheatSheetEndpoints
	Resume         ResumeEndpoints
	SubmitInquiry  func(context.Context, inquiry.SubmitCommand) (s.ID, error)
	Ready          func(context.Context) health.Readiness
	AllowedOrigins []string
	Log            *slog.Logger
	Timeout        time.Duration
}
type requestKey struct{}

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
	registerInquiry(mux, prefix, c.SubmitInquiry)
	registerHealth(mux, c.Ready)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requests.Add(1)
		id := string(s.NewID())
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), requestKey{}, id), c.Timeout)
		defer cancel()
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
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, If-None-Match")
				w.Header().Set("Access-Control-Expose-Headers", "ETag, X-Request-ID")
			} else if r.Method == "POST" || r.Method == "OPTIONS" {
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
		mux.ServeHTTP(w, r)
	})
}
