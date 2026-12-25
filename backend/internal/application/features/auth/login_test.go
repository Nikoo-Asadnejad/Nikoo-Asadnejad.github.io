package auth

import (
	"context"
	"errors"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

type fakeStore struct {
	Store
	u         *user.User
	err       error
	created   int
	createErr error
}

func (f *fakeStore) FindUser(context.Context, string) (*user.User, error) { return f.u, f.err }
func (f *fakeStore) CreateSession(context.Context, Session) error         { f.created++; return f.createErr }

type fakePassword struct{ used string }

func (p *fakePassword) Verify(hash, password string) bool {
	p.used = hash
	return hash == "real" && password == " correct "
}

type fakeToken struct{ Tokens }

func (fakeToken) Issue(Claims) (string, error) { return "token", nil }
func TestLoginPreservesPasswordAndHidesUnknownUser(t *testing.T) {
	pw := &fakePassword{}
	store := &fakeStore{u: &user.User{Root: s.NewRoot(testutil.NewID()), Active: true, PasswordHash: "real", AuthVersion: 1}}
	h := LoginHandler{Store: store, Tokens: fakeToken{}, Passwords: pw, DummyHash: "dummy"}
	out, e := h.Handle(context.Background(), LoginCommand{Username: "Nikoo", Password: " correct "})
	if e != nil || out.AccessToken == "" || store.created != 1 {
		t.Fatal(e)
	}
	store.u = nil
	store.err = s.ErrNotFound
	if _, e = h.Handle(context.Background(), LoginCommand{Username: "unknown", Password: "x"}); !errors.Is(e, s.ErrUnauthorized) || pw.used != "dummy" {
		t.Fatal(e)
	}
	store.err = s.ErrUnavailable
	if _, e = h.Handle(context.Background(), LoginCommand{Username: "unknown", Password: "x"}); !errors.Is(e, s.ErrUnavailable) {
		t.Fatal(e)
	}
}
func TestNoTokenWhenSessionCreationFails(t *testing.T) {
	store := &fakeStore{u: &user.User{Root: s.NewRoot(testutil.NewID()), Active: true, PasswordHash: "real", AuthVersion: 1}, createErr: s.ErrUnavailable}
	out, e := (LoginHandler{Store: store, Tokens: fakeToken{}, Passwords: &fakePassword{}}).Handle(context.Background(), LoginCommand{Username: "nikoo", Password: " correct "})
	if !errors.Is(e, s.ErrUnavailable) || out.AccessToken != "" {
		t.Fatal("issued token without durable session", e)
	}
}

func (f *fakeStore) NextID(context.Context) (s.ID, error) { return testutil.NewID(), nil }
