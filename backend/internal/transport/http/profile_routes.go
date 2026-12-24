package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	resumeview "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
	"net/http"
)

type ProfileEndpoints struct {
	Links      func(context.Context) ([]resumeview.Link, error)
	Get        func(context.Context) (profile.Profile, error)
	Image      func(context.Context) (readmodel.Image, error)
	Highlights func(context.Context) ([]skill.Skill, error)
}

func (e ProfileEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Links != nil {
		mux.HandleFunc("GET "+prefix+"/profile/links", get(e.Links))
	}
	if e.Get != nil {
		mux.HandleFunc("GET "+prefix+"/profile", get(e.Get))
	}
	if e.Image != nil {
		mux.HandleFunc("GET "+prefix+"/profile/image", get(e.Image))
	}
	if e.Highlights != nil {
		mux.HandleFunc("GET "+prefix+"/profile/highlight-skills", get(e.Highlights))
	}
}
