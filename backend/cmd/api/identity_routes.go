package main

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/role"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/user"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/auth"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
)

func identityEndpoints(reader postgres.Reader, store ports.UnitOfWork) httpapi.IdentityEndpoints {
	return httpapi.IdentityEndpoints{
		Users: httpapi.RootEndpoints[user.CreateCommand, user.Item]{Create: (user.CreateHandler{UOW: store, Passwords: auth.Passwords{}}).Handle, Get: (user.GetHandler{UOW: store}).Handle, List: (user.ListHandler{Reader: reader}).Handle, Patch: (user.PatchHandler{UOW: store}).Handle, Update: func(ctx context.Context, id s.ID, in user.CreateCommand, v int64) (user.Item, error) {
			if in.Password != "" || in.RoleIDs != nil {
				return user.Item{}, s.Invalid("use dedicated password and role commands")
			}
			return (user.UpdateHandler{UOW: store}).Handle(ctx, id, in.Fields, v)
		}, Delete: func(ctx context.Context, id s.ID, v int64) error {
			_, e := (user.DeleteHandler{UOW: store}).Handle(ctx, id, v)
			return e
		}, Version: func(x user.Item) int64 { return x.Version }, ID: func(x user.Item) s.ID { return x.ID }},
		Roles: httpapi.RootEndpoints[role.CreateCommand, role.Item]{Create: (role.CreateHandler{UOW: store}).Handle, Get: (role.GetHandler{UOW: store}).Handle, List: (role.ListHandler{Reader: reader}).Handle, Patch: (role.PatchHandler{UOW: store}).Handle, Update: func(ctx context.Context, id s.ID, in role.CreateCommand, v int64) (role.Item, error) {
			if in.PermissionCodes != nil {
				return role.Item{}, s.Invalid("use permission replacement command")
			}
			return (role.UpdateHandler{UOW: store}).Handle(ctx, id, in.Fields, v)
		}, Delete: func(ctx context.Context, id s.ID, v int64) error {
			_, e := (role.DeleteHandler{UOW: store}).Handle(ctx, id, v)
			return e
		}, Version: func(x role.Item) int64 { return x.Version }, ID: func(x role.Item) s.ID { return x.ID }},
		AssignRoles: (user.AssignRolesHandler{UOW: store}).Handle, SetPermissions: (role.SetPermissionsHandler{UOW: store}).Handle, Permissions: func(ctx context.Context) ([]string, error) {
			if e := security.Require(ctx, "roles.read"); e != nil {
				return nil, e
			}
			return reader.PermissionCatalog(ctx)
		}}
}
