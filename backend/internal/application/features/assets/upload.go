package assets

import (
	"bytes"
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
)

type Receipt struct {
	ID          s.ID   `json:"id"`
	URL         string `json:"url"`
	ContentType string `json:"contentType"`
	Size        int    `json:"size"`
}
type Store interface {
	NextID(context.Context) (s.ID, error)
	Put(context.Context, s.ID, string, string, []byte) (Receipt, error)
}
type UploadHandler struct{ Store Store }

func (h UploadHandler) Handle(ctx context.Context, data []byte) (Receipt, error) {
	var out Receipt
	if e := security.Require(ctx, "assets.create"); e != nil {
		return out, e
	}
	if h.Store == nil {
		return out, s.ErrUnavailable
	}
	if len(data) == 0 || len(data) > 5<<20 {
		return out, s.Invalid("asset must be at most 5 MiB")
	}
	typ := http.DetectContentType(data)
	ext := ""
	switch typ {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "application/pdf":
		ext = ".pdf"
	default:
		return out, s.Invalid("only PNG, JPEG and PDF assets are accepted")
	}
	if ext != ".pdf" {
		cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 12000 || cfg.Height > 12000 || int64(cfg.Width)*int64(cfg.Height) > 40_000_000 {
			return out, s.Invalid("invalid or oversized image dimensions")
		}
	}
	id, e := h.Store.NextID(ctx)
	if e != nil {
		return out, e
	}
	return h.Store.Put(ctx, id, ext, typ, data)
}
