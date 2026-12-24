package main

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/group"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
)

func focusedEndpoints(store ports.UnitOfWork) httpapi.FocusedEndpoints {
	t := command.Transaction{UOW: store}
	return httpapi.FocusedEndpoints{ProfileSections: (profile.GetSectionsHandler{UOW: store}).Handle, SetImage: (profile.SetImageHandler{Transaction: t}).Handle, SetHighlights: (profile.SetHighlightsHandler{Transaction: t}).Handle, GroupOrder: (group.ReorderHandler{Transaction: t}).Handle, Groups: httpapi.ChildEndpoints[group.Fields, group.Result, group.ListResult]{Create: (group.CreateHandler{Transaction: t}).Handle, Get: (group.GetHandler{UOW: store}).Handle, List: (group.ListHandler{UOW: store}).Handle, Update: (group.UpdateHandler{Transaction: t}).Handle, Patch: (group.PatchHandler{Transaction: t}).Handle, Delete: func(ctx context.Context, id s.ID, v int64) (int64, error) {
		out, e := (group.DeleteHandler{Transaction: t}).Handle(ctx, id, v)
		return out.ResumeVersion, e
	}, Version: func(x group.Result) int64 { return x.ResumeVersion }, ListVersion: func(x group.ListResult) int64 { return x.ResumeVersion }, ID: func(x group.Result) s.ID { return x.Item.ID }}}
}
