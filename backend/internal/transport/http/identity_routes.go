package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/role"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/user"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
)

type IdentityEndpoints struct {
	Users          RootEndpoints[user.CreateCommand, user.Item]
	Roles          RootEndpoints[role.CreateCommand, role.Item]
	AssignRoles    func(context.Context, s.ID, user.RoleSelection, int64) (user.Item, error)
	SetPermissions func(context.Context, s.ID, role.PermissionSelection, int64) (role.Item, error)
	Permissions    func(context.Context) ([]string, error)
}

func (e IdentityEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Users.Create != nil {
		e.Users.register(mux, prefix+"/users")
	}
	if e.Roles.Create != nil {
		e.Roles.register(mux, prefix+"/roles")
	}
	if e.AssignRoles != nil {
		mux.HandleFunc("PUT "+prefix+"/users/{id}/roles", func(w http.ResponseWriter, r *http.Request) {
			v, ok := expectedVersion(w, r)
			if !ok {
				return
			}
			in, ok := decodeAdmin[user.RoleSelection](w, r)
			if !ok {
				return
			}
			out, err := e.AssignRoles(r.Context(), s.ParseID(r.PathValue("id")), in, v)
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.Version)
			write(w, 200, out)
		})
	}
	if e.SetPermissions != nil {
		mux.HandleFunc("PUT "+prefix+"/roles/{id}/permissions", func(w http.ResponseWriter, r *http.Request) {
			v, ok := expectedVersion(w, r)
			if !ok {
				return
			}
			in, ok := decodeAdmin[role.PermissionSelection](w, r)
			if !ok {
				return
			}
			out, err := e.SetPermissions(r.Context(), s.ParseID(r.PathValue("id")), in, v)
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.Version)
			write(w, 200, out)
		})
	}
	if e.Permissions != nil {
		mux.HandleFunc("GET "+prefix+"/permissions", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.Permissions(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			write(w, 200, out)
		})
	}
}
