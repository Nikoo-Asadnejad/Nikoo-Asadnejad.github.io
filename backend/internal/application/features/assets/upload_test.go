package assets

import (
	"bytes"
	"context"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"image"
	"image/png"
	"testing"
)

type memoryStore struct{ calls int }

func (m *memoryStore) Put(_ context.Context, id s.ID, extension, typ string, data []byte) (Receipt, error) {
	m.calls++
	return Receipt{ID: id, URL: "https://cdn.example/" + id.String() + extension, ContentType: typ, Size: len(data)}, nil
}
func TestUploadPermissionsAndActualType(t *testing.T) {
	store := &memoryStore{}
	handler := UploadHandler{Store: store}
	if _, e := handler.Handle(context.Background(), []byte("data")); !errors.Is(e, s.ErrUnauthorized) {
		t.Fatal(e)
	}
	ctx := security.WithActor(context.Background(), security.Actor{ID: testutil.NewID(), Permissions: []string{"assets.create"}})
	if _, e := handler.Handle(ctx, []byte("<svg></svg>")); !errors.Is(e, s.ErrInvalid) {
		t.Fatal(e)
	}
	var imageBytes bytes.Buffer
	_ = png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	out, e := handler.Handle(ctx, imageBytes.Bytes())
	if e != nil || out.ContentType != "image/png" || store.calls != 1 {
		t.Fatal(out, e)
	}
	if _, e = handler.Handle(ctx, make([]byte, (5<<20)+1)); !errors.Is(e, s.ErrInvalid) {
		t.Fatal("oversized asset accepted", e)
	}
}

func (m *memoryStore) NextID(context.Context) (s.ID, error) { return testutil.NewID(), nil }
