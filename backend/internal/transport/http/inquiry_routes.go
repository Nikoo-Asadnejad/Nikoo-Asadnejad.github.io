package httpapi

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type rateEntry struct {
	n     int
	until time.Time
}
type limiter struct {
	mu      sync.Mutex
	entries map[string]rateEntry
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	x := l.entries[key]
	if now.After(x.until) {
		if len(l.entries) >= 4096 {
			for k, v := range l.entries {
				if now.After(v.until) {
					delete(l.entries, k)
				}
			}
			if len(l.entries) >= 4096 {
				return false
			}
		}
		x = rateEntry{until: now.Add(time.Minute)}
	}
	if x.n >= 5 {
		return false
	}
	x.n++
	l.entries[key] = x
	return true
}

func registerInquiry(mux *http.ServeMux, prefix string, submit func(context.Context, inquiry.SubmitCommand) (s.ID, error)) {
	if submit == nil {
		return
	}
	lim := &limiter{entries: map[string]rateEntry{}}
	mux.HandleFunc("POST "+prefix+"/inquiries", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		host, _, e := net.SplitHostPort(r.RemoteAddr)
		if e != nil {
			host = r.RemoteAddr
		}
		if !lim.allow(host) {
			w.Header().Set("Retry-After", "60")
			fail(w, r, 429, "rate_limited", "Try again later")
			return
		}
		if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
			fail(w, r, 415, "unsupported_media_type", "Use application/json")
			return
		}
		var input struct {
			Name    string `json:"name"`
			Email   string `json:"email"`
			Subject string `json:"subject"`
			Message string `json:"message"`
			Website string `json:"website,omitempty"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		d.DisallowUnknownFields()
		if e := d.Decode(&input); e != nil {
			fail(w, r, 400, "validation_error", "Invalid request body")
			return
		}
		if e := d.Decode(new(any)); e != io.EOF || input.Website != "" {
			fail(w, r, 400, "validation_error", "Invalid request body")
			return
		}
		id, e := submit(r.Context(), inquiry.SubmitCommand{Name: input.Name, Email: input.Email, Subject: input.Subject, Message: input.Message, IdempotencyKey: r.Header.Get("Idempotency-Key")})
		if e != nil {
			report(w, r, e)
			return
		}
		write(w, 201, map[string]string{"id": id.String()})
	})
}
