package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/assets"
	"io"
	"net/http"
)

type OperationsEndpoints struct {
	Upload     func(context.Context, []byte) (assets.Receipt, error)
	Publishing func(context.Context) (any, error)
}

func (e OperationsEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Upload != nil {
		mux.HandleFunc("POST "+prefix+"/assets", func(w http.ResponseWriter, r *http.Request) {
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
			if err != nil {
				fail(w, r, 400, "validation_error", "Asset exceeds 5 MiB")
				return
			}
			out, err := e.Upload(r.Context(), data)
			if err != nil {
				report(w, r, err)
				return
			}
			write(w, 201, out)
		})
	}
	if e.Publishing != nil {
		mux.HandleFunc("GET "+prefix+"/publishing/jobs", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.Publishing(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			write(w, 200, out)
		})
	}
}
