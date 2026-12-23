package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/health"
	"net/http"
)

func registerHealth(mux *http.ServeMux, ready func(context.Context) health.Readiness) {
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		write(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		v := health.Readiness{Status: "unavailable", Postgres: "unavailable"}
		if ready != nil {
			v = ready(r.Context())
		}
		status := 200
		if v.Status == "unavailable" {
			status = 503
		}
		write(w, status, v)
	})
}
