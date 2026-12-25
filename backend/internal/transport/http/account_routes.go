package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/user"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
)

type AccountEndpoints struct {
	Me             func(context.Context) (auth.Me, error)
	ChangePassword func(context.Context, auth.PasswordCommand) error
	LogoutAll      func(context.Context) error
	ResetPassword  func(context.Context, s.ID, user.ResetPasswordCommand, int64) (user.Item, error)
}

func (e AccountEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Me != nil {
		mux.HandleFunc("GET "+prefix+"/auth/me", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.Me(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			write(w, 200, out)
		})
	}
	if e.ChangePassword != nil {
		mux.HandleFunc("PUT "+prefix+"/auth/password", func(w http.ResponseWriter, r *http.Request) {
			in, ok := decodeAdmin[auth.PasswordCommand](w, r)
			if !ok {
				return
			}
			if err := e.ChangePassword(r.Context(), in); err != nil {
				report(w, r, err)
				return
			}
			w.WriteHeader(204)
		})
	}
	if e.LogoutAll != nil {
		mux.HandleFunc("POST "+prefix+"/auth/logout-all", func(w http.ResponseWriter, r *http.Request) {
			if err := e.LogoutAll(r.Context()); err != nil {
				report(w, r, err)
				return
			}
			w.WriteHeader(204)
		})
	}
	if e.ResetPassword != nil {
		mux.HandleFunc("PUT "+prefix+"/users/{id}/password", func(w http.ResponseWriter, r *http.Request) {
			v, ok := expectedVersion(w, r)
			if !ok {
				return
			}
			in, ok := decodeAdmin[user.ResetPasswordCommand](w, r)
			if !ok {
				return
			}
			out, err := e.ResetPassword(r.Context(), s.ParseID(r.PathValue("id")), in, v)
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.Version)
			write(w, 200, out)
		})
	}
}
