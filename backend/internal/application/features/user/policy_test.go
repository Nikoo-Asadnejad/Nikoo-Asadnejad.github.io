package user

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"strings"
	"sync"
	"testing"
)

type memoryPolicy struct {
	ports.Work
	mu    sync.Mutex
	users map[s.ID]*domain.User
}
type usersRepository struct {
	domain.Repository
	m *memoryPolicy
}

func (r usersRepository) GetByID(_ context.Context, id s.ID) (*domain.User, error) {
	u, ok := r.m.users[id]
	if !ok {
		return nil, s.ErrNotFound
	}
	copy := *u
	copy.RoleIDs = append([]s.ID{}, u.RoleIDs...)
	return &copy, nil
}
func (r usersRepository) Save(_ context.Context, u *domain.User, v int64) error {
	if r.m.users[u.ID].Version != v {
		return s.ErrConflict
	}
	copy := *u
	copy.Version = v + 1
	r.m.users[u.ID] = &copy
	return nil
}
func (m *memoryPolicy) Users() domain.Repository           { return usersRepository{m: m} }
func (m *memoryPolicy) LockIdentity(context.Context) error { return nil }
func (m *memoryPolicy) RecordAudit(context.Context) error  { return nil }
func (m *memoryPolicy) RefreshActor(ctx context.Context) (security.Actor, error) {
	a, e := security.Current(ctx)
	if e != nil {
		return a, e
	}
	u := m.users[a.ID]
	if u == nil || !u.Active || u.AuthVersion != a.AuthVersion {
		return a, s.ErrUnauthorized
	}
	return a, nil
}
func (m *memoryPolicy) ActiveOwnerCount(context.Context) (int64, error) {
	var n int64
	for _, u := range m.users {
		if u.Active && !u.Deleted && !u.MustChangePassword {
			for _, id := range u.RoleIDs {
				if id == s.OwnerRoleID {
					n++
				}
			}
		}
	}
	return n, nil
}
func (m *memoryPolicy) Within(ctx context.Context, fn func(ports.Work) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	before := map[s.ID]*domain.User{}
	for id, u := range m.users {
		copy := *u
		before[id] = &copy
	}
	if e := fn(m); e != nil {
		m.users = before
		return e
	}
	return nil
}
func owner() *domain.User {
	return &domain.User{Root: s.NewRoot(testutil.NewID()), Username: "owner", NormalizedUsername: "owner", PasswordHash: "never-return-this-hash", Active: true, AuthVersion: 1, RoleIDs: []s.ID{s.OwnerRoleID}}
}
func actor(u *domain.User) context.Context {
	return security.WithActor(context.Background(), security.Actor{ID: u.ID, AuthVersion: u.AuthVersion, IsOwner: true, Permissions: []string{"users.update", "users.delete", "users.read"}})
}
func TestConcurrentOwnerRemovalRetainsOneOwner(t *testing.T) {
	a, b := owner(), owner()
	b.Username = "owner2"
	b.NormalizedUsername = "owner2"
	m := &memoryPolicy{users: map[s.ID]*domain.User{a.ID: a, b.ID: b}}
	errorsOut := make(chan error, 2)
	var wg sync.WaitGroup
	for _, u := range []*domain.User{a, b} {
		wg.Add(1)
		go func(u *domain.User) {
			defer wg.Done()
			_, e := (UpdateHandler{UOW: m}).Handle(actor(u), u.ID, Fields{Username: u.Username, Status: "Disabled"}, 1)
			errorsOut <- e
		}(u)
	}
	wg.Wait()
	close(errorsOut)
	conflicts := 0
	for e := range errorsOut {
		if errors.Is(e, s.ErrConflict) {
			conflicts++
		} else if e != nil {
			t.Fatal(e)
		}
	}
	count, _ := m.ActiveOwnerCount(context.Background())
	if count != 1 || conflicts != 1 {
		t.Fatalf("owners=%d conflicts=%d", count, conflicts)
	}
}
func TestLastOwnerDeleteRollsBackAndDTOExcludesCredentials(t *testing.T) {
	u := owner()
	m := &memoryPolicy{users: map[s.ID]*domain.User{u.ID: u}}
	if _, e := (DeleteHandler{UOW: m}).Handle(actor(u), u.ID, 1); !errors.Is(e, s.ErrConflict) {
		t.Fatal(e)
	}
	if !m.users[u.ID].Active || m.users[u.ID].Deleted || m.users[u.ID].Version != 1 {
		t.Fatal("last owner mutation was committed")
	}
	data, _ := json.Marshal(FromEntity(u))
	if strings.Contains(string(data), u.PasswordHash) || strings.Contains(string(data), "passwordHash") {
		t.Fatal("credential leaked into admin DTO")
	}
}
func TestPermissionGrantCannotExceedActor(t *testing.T) {
	ctx := security.WithActor(context.Background(), security.Actor{ID: testutil.NewID(), Permissions: []string{"roles.update", "projects.read"}})
	if e := security.Grant(ctx, []string{"users.create"}); !errors.Is(e, s.ErrForbidden) {
		t.Fatal(e)
	}
	if e := security.Grant(ctx, []string{"projects.read"}); e != nil {
		t.Fatal(e)
	}
	ctx = security.WithActor(context.Background(), security.Actor{ID: testutil.NewID(), MustChangePassword: true, Permissions: []string{"projects.read"}})
	if e := security.Require(ctx, "projects.read"); !errors.Is(e, s.ErrForbidden) {
		t.Fatal("restricted principal authorized", e)
	}
}
