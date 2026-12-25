package httpapi

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

func decodeAdmin[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var in T
	typ, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || typ != "application/json" {
		fail(w, r, 415, "unsupported_media_type", "Use application/json")
		return in, false
	}
	limit := int64(64 << 10)
	if strings.HasPrefix(r.URL.Path, "/api/v1/admin/articles") || strings.HasPrefix(r.URL.Path, "/api/v1/admin/cheat-sheets") {
		limit = (2 << 20) + (64 << 10)
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if e = d.Decode(&in); e != nil {
		fail(w, r, 400, "validation_error", "Invalid request body")
		return in, false
	}
	if e = d.Decode(new(any)); e != io.EOF {
		fail(w, r, 400, "validation_error", "Invalid request body")
		return in, false
	}
	return in, true
}
func expectedVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	v := r.Header.Get("If-Match")
	if v == "" {
		fail(w, r, 428, "precondition_required", "If-Match aggregate version required")
		return 0, false
	}
	if len(v) < 3 || v[0] != '"' || v[len(v)-1] != '"' {
		fail(w, r, 400, "validation_error", "Use a quoted integer If-Match")
		return 0, false
	}
	n, e := strconv.ParseInt(strings.Trim(v, "\""), 10, 64)
	if e != nil || n < 1 {
		fail(w, r, 400, "validation_error", "Invalid version")
		return 0, false
	}
	return n, true
}
func versionHeader(w http.ResponseWriter, v int64) {
	w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(v, 10)))
}

type ChildEndpoints[F, R, L any] struct {
	Create      func(context.Context, F, int64) (R, error)
	Get         func(context.Context, s.ID) (R, error)
	List        func(context.Context) (L, error)
	Update      func(context.Context, s.ID, F, int64) (R, error)
	Patch       func(context.Context, s.ID, map[string]json.RawMessage, int64) (R, error)
	Delete      func(context.Context, s.ID, int64) (int64, error)
	Version     func(R) int64
	ListVersion func(L) int64
	ID          func(R) s.ID
}

func (e ChildEndpoints[F, R, L]) register(mux *http.ServeMux, path string) {
	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		out, err := e.List(r.Context())
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.ListVersion(out))
		write(w, 200, out)
	})
	mux.HandleFunc("GET "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := e.Get(r.Context(), s.ParseID(r.PathValue("id")))
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[F](w, r)
		if !ok {
			return
		}
		out, err := e.Create(r.Context(), in, v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		w.Header().Set("Location", path+"/"+e.ID(out).String())
		write(w, 201, out)
	})
	mux.HandleFunc("PUT "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[F](w, r)
		if !ok {
			return
		}
		out, err := e.Update(r.Context(), s.ParseID(r.PathValue("id")), in, v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("PATCH "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[map[string]json.RawMessage](w, r)
		if !ok {
			return
		}
		out, err := e.Patch(r.Context(), s.ParseID(r.PathValue("id")), in, v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("DELETE "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		next, err := e.Delete(r.Context(), s.ParseID(r.PathValue("id")), v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, next)
		w.WriteHeader(204)
	})
}

type RootEndpoints[F, R any] struct {
	Create  func(context.Context, F) (R, error)
	Get     func(context.Context, s.ID) (R, error)
	List    func(context.Context, query.Filter) (query.Page[R], error)
	Update  func(context.Context, s.ID, F, int64) (R, error)
	Patch   func(context.Context, s.ID, map[string]json.RawMessage, int64) (R, error)
	Delete  func(context.Context, s.ID, int64) error
	Version func(R) int64
	ID      func(R) s.ID
}

func (e RootEndpoints[F, R]) register(mux *http.ServeMux, path string) {
	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		f, err := filter(r)
		if err != nil {
			report(w, r, err)
			return
		}
		out, err := e.List(r.Context(), f)
		if err != nil {
			report(w, r, err)
			return
		}
		write(w, 200, out)
	})
	mux.HandleFunc("GET "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := e.Get(r.Context(), s.ParseID(r.PathValue("id")))
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		in, ok := decodeAdmin[F](w, r)
		if !ok {
			return
		}
		out, err := e.Create(r.Context(), in)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		w.Header().Set("Location", path+"/"+e.ID(out).String())
		write(w, 201, out)
	})
	mux.HandleFunc("PUT "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[F](w, r)
		if !ok {
			return
		}
		out, err := e.Update(r.Context(), s.ParseID(r.PathValue("id")), in, v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("PATCH "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[map[string]json.RawMessage](w, r)
		if !ok {
			return
		}
		out, err := e.Patch(r.Context(), s.ParseID(r.PathValue("id")), in, v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("DELETE "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		if err := e.Delete(r.Context(), s.ParseID(r.PathValue("id")), v); err != nil {
			report(w, r, err)
			return
		}
		w.WriteHeader(204)
	})
}
func referencePatch[T any](fn func(context.Context, T, int64) (int64, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[T](w, r)
		if !ok {
			return
		}
		next, e := fn(r.Context(), in, v)
		if e != nil {
			report(w, r, e)
			return
		}
		versionHeader(w, next)
		write(w, 200, map[string]int64{"version": next})
	}
}
