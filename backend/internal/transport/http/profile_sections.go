package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/group"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
)

type FocusedEndpoints struct {
	ProfileSections func(context.Context) (profile.Sections, error)
	SetImage        func(context.Context, profile.ImageFields, int64) (int64, error)
	SetHighlights   func(context.Context, []s.ID, int64) (int64, error)
	Groups          ChildEndpoints[group.Fields, group.Result, group.ListResult]
	GroupOrder      func(context.Context, []s.ID, int64) (int64, error)
}

func (e FocusedEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.ProfileSections != nil {
		mux.HandleFunc("GET "+prefix+"/profile/image", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.ProfileSections(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.Version)
			write(w, 200, out.Image)
		})
		mux.HandleFunc("GET "+prefix+"/profile/highlight-skills", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.ProfileSections(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.Version)
			write(w, 200, out.HighlightSkillIDs)
		})
	}
	if e.SetImage != nil {
		mux.HandleFunc("PUT "+prefix+"/profile/image", referencePatch(e.SetImage))
		mux.HandleFunc("DELETE "+prefix+"/profile/image", func(w http.ResponseWriter, r *http.Request) {
			v, ok := expectedVersion(w, r)
			if !ok {
				return
			}
			next, err := e.SetImage(r.Context(), profile.ImageFields{}, v)
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, next)
			w.WriteHeader(204)
		})
	}
	if e.SetHighlights != nil {
		mux.HandleFunc("PUT "+prefix+"/profile/highlight-skills", referencePatch(e.SetHighlights))
	}
	if e.Groups.Create != nil {
		e.Groups.register(mux, prefix+"/resume/skills/groups")
	}
	if e.GroupOrder != nil {
		mux.HandleFunc("PUT "+prefix+"/resume/skills/groups/order", referencePatch(e.GroupOrder))
	}
}
