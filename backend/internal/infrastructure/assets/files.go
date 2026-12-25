package assets

import (
	"context"
	app "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/assets"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"os"
	"path/filepath"
	"strings"
)

type Metadata interface {
	NextID(context.Context) (s.ID, error)
	RecordAsset(context.Context, app.Receipt, string) error
}
type Files struct {
	Directory, PublicBase string
	Metadata              Metadata
}

func (f Files) NextID(ctx context.Context) (s.ID, error) {
	if f.Metadata == nil {
		return 0, s.ErrUnavailable
	}
	return f.Metadata.NextID(ctx)
}

func (f Files) Put(ctx context.Context, id s.ID, extension, typ string, data []byte) (app.Receipt, error) {
	if f.Directory == "" || !filepath.IsAbs(f.Directory) || !s.URL(f.PublicBase, false, false) || f.Metadata == nil {
		return app.Receipt{}, s.ErrUnavailable
	}
	if e := os.MkdirAll(f.Directory, 0755); e != nil {
		return app.Receipt{}, s.ErrUnavailable
	}
	key := id.String() + extension
	path := filepath.Join(f.Directory, key)
	file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return app.Receipt{}, s.ErrUnavailable
	}
	_, e = file.Write(data)
	if e == nil {
		e = file.Sync()
	}
	closeErr := file.Close()
	if e != nil || closeErr != nil {
		_ = os.Remove(path)
		return app.Receipt{}, s.ErrUnavailable
	}
	out := app.Receipt{ID: id, URL: strings.TrimRight(f.PublicBase, "/") + "/" + key, ContentType: typ, Size: len(data)}
	if e = f.Metadata.RecordAsset(ctx, out, key); e != nil {
		_ = os.Remove(path)
		return app.Receipt{}, e
	}
	return out, nil
}
