package health

import (
	"context"
)

type ReadyHandler struct {
	DatabasePing func(context.Context) error
	CachePing    func(context.Context) error
}
type Readiness struct {
	Status   string `json:"status"`
	Postgres string `json:"postgres"`
	Redis    string `json:"redis,omitempty"`
}

func (h ReadyHandler) Handle(ctx context.Context) Readiness {
	if h.DatabasePing == nil || h.DatabasePing(ctx) != nil {
		return Readiness{Status: "unavailable", Postgres: "unavailable"}
	}
	if h.CachePing == nil || h.CachePing(ctx) != nil {
		return Readiness{Status: "degraded", Postgres: "ok", Redis: "unavailable"}
	}
	return Readiness{Status: "ok", Postgres: "ok", Redis: "ok"}
}
