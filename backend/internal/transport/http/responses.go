package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
	"strconv"
)

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	if fn, ok := r.Context().Value(rejectionKey{}).(func(context.Context, int)); ok && fn != nil {
		fn(r.Context(), status)
	}
	failures.Add(1)
	w.Header().Set("Cache-Control", "no-store")
	id, _ := r.Context().Value(requestKey{}).(string)
	write(w, status, errorBody{code, message, id})
}
func report(w http.ResponseWriter, r *http.Request, e error) {
	switch {
	case errors.Is(e, s.ErrUnauthorized):
		fail(w, r, 401, "invalid_credentials", "Invalid credentials or session")
	case errors.Is(e, s.ErrForbidden):
		fail(w, r, 403, "forbidden", "Permission denied")
	case errors.Is(e, s.ErrInvalid):
		fail(w, r, 400, "validation_error", e.Error())
	case errors.Is(e, s.ErrNotFound):
		fail(w, r, 404, "not_found", "Resource not found")
	case errors.Is(e, s.ErrConflict):
		fail(w, r, 409, "conflict", "Conflicting request or version")
	default:
		fail(w, r, 503, "unavailable", "Service temporarily unavailable")
	}
}
func get[T any](fn func(context.Context) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, e := fn(r.Context())
		if e != nil {
			report(w, r, e)
			return
		}
		public(w, r, v)
	}
}
func public(w http.ResponseWriter, r *http.Request, v any) {
	representation, e := query.PublicRepresentation(v)
	if e != nil {
		report(w, r, e)
		return
	}
	tag := representation.ETag
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d, must-revalidate", int(representation.MaxAge.Seconds())))
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(304)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(representation.Body)
}
func filter(r *http.Request) (query.Filter, error) {
	f := query.Filter{Search: r.URL.Query().Get("search")}
	if r.URL.Path == "/api/v1/admin/skills" && r.URL.Query().Has("q") {
		f.Search = r.URL.Query().Get("q")
	}
	for key, target := range map[string]*int{"page": &f.Page, "limit": &f.Limit} {
		if v := r.URL.Query().Get(key); v != "" {
			n, e := strconv.Atoi(v)
			if e != nil || n < 1 {
				return f, s.Invalid("invalid " + key)
			}
			*target = n
		}
	}
	return f, nil
}
func listing[T any](fn func(context.Context, query.Filter) (query.Page[T], error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, e := filter(r)
		if e != nil {
			report(w, r, e)
			return
		}
		v, e := fn(r.Context(), f)
		if e != nil {
			report(w, r, e)
			return
		}
		public(w, r, v)
	}
}
func detail[T any](fn func(context.Context, string) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		v, e := fn(r.Context(), slug)
		if e != nil {
			report(w, r, e)
			return
		}
		public(w, r, v)
	}
}
