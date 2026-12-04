package agent

import (
	"errors"
	"os/user"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/spf13/afero"
)

type userRunner struct {
	name string
	args []string
	err  error
}

func (r *userRunner) Run(name string, args ...string) error {
	r.name = name
	r.args = append([]string{}, args...)
	return r.err
}

func (r *userRunner) RunEnv(env []string, name string, args ...string) error {
	return r.Run(name, args...)
}

func (r *userRunner) RunDir(dir string, name string, args ...string) error {
	return r.Run(name, args...)
}

func (r *userRunner) RunEnvDir(env []string, dir string, name string, args ...string) error {
	return r.RunEnv(env, name, args...)
}

func testUserLayout(r layout.Runner) *layout.Layout {
	return &layout.Layout{
		FS:       afero.NewMemMapFs(),
		Root:     "/root",
		Var:      "/var",
		Etc:      "/etc",
		Bin:      "/usr/local/bin",
		Run:      "/run",
		Proc:     "/proc",
		Runner:   r,
		Returner: layout.NoopReturner{},
	}
}

func withUserLookup(t *testing.T, fn func(string) (*user.User, error)) {
	t.Helper()

	old := userLookup
	userLookup = fn

	t.Cleanup(func() {
		userLookup = old
	})
}

func withGroupLookup(t *testing.T, fn func(string) (*user.Group, error)) {
	t.Helper()

	old := groupLookup
	groupLookup = fn

	t.Cleanup(func() {
		groupLookup = old
	})
}

func TestUserHandlerExistingUser(t *testing.T) {
	r := &userRunner{}
	lyt := testUserLayout(r)

	withUserLookup(t, func(name string) (*user.User, error) {
		if name != "www-data" {
			t.Fatalf("lookup name = %q, want %q", name, "www-data")
		}

		return &user.User{
			Username: "www-data",
			Uid:      "33",
			Gid:      "33",
		}, nil
	})

	got, id, err := SystemUserHandler(lyt, protocol.SystemUser{
		Name: "www-data",
	})
	if err != nil {
		t.Fatalf("SystemUserHandler() error = %v", err)
	}

	if got != `[ok] user "www-data" exists` {
		t.Fatalf("status = %q", got)
	}

	wantID := protocol.UserID{
		Name: "www-data",
		UID:  "33",
		GID:  "33",
	}
	if id != wantID {
		t.Fatalf("id = %#v, want %#v", id, wantID)
	}

	if r.name != "" {
		t.Fatalf("Run() was called unexpectedly: %s %v", r.name, r.args)
	}
}

func TestUserHandlerCreatesUser(t *testing.T) {
	r := &userRunner{}
	lyt := testUserLayout(r)

	calls := 0
	withUserLookup(t, func(name string) (*user.User, error) {
		calls++

		if name != "app" {
			t.Fatalf("lookup name = %q, want %q", name, "app")
		}

		if calls == 1 {
			return nil, user.UnknownUserError(name)
		}

		return &user.User{
			Username: "app",
			Uid:      "1001",
			Gid:      "1001",
		}, nil
	})

	got, id, err := SystemUserHandler(lyt, protocol.SystemUser{
		Name:    "app",
		System:  true,
		HomeDir: "/var/lib/app",
		Shell:   "/usr/sbin/nologin",
		Comment: "Application User",
		Groups:  []string{"www-data", "adm"},
	})
	if err != nil {
		t.Fatalf("SystemUserHandler() error = %v", err)
	}

	if got != `[do] user "app" has been created` {
		t.Fatalf("status = %q", got)
	}

	wantArgs := []string{
		"--system",
		"--home", "/var/lib/app",
		"--create-home",
		"--shell", "/usr/sbin/nologin",
		"--comment", "Application User",
		"--groups", "www-data,adm",
		"app",
	}

	if r.name != "useradd" {
		t.Fatalf("command = %q, want %q", r.name, "useradd")
	}
	if !reflect.DeepEqual(r.args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", r.args, wantArgs)
	}

	wantID := protocol.UserID{
		Name: "app",
		UID:  "1001",
		GID:  "1001",
	}
	if id != wantID {
		t.Fatalf("id = %#v, want %#v", id, wantID)
	}
}

func TestUserHandlerMissingName(t *testing.T) {
	_, _, err := SystemUserHandler(testUserLayout(&userRunner{}), protocol.SystemUser{})
	if err == nil {
		t.Fatalf("SystemUserHandler() error = nil, want error")
	}
}

func TestUserHandlerUseraddFails(t *testing.T) {
	r := &userRunner{
		err: errors.New("boom"),
	}
	lyt := testUserLayout(r)

	withUserLookup(t, func(name string) (*user.User, error) {
		return nil, user.UnknownUserError(name)
	})

	_, _, err := SystemUserHandler(lyt, protocol.SystemUser{
		Name: "app",
	})
	if err == nil {
		t.Fatalf("SystemUserHandler() error = nil, want error")
	}
}

func TestUserHandlerCreatedButNotFound(t *testing.T) {
	lyt := testUserLayout(&userRunner{})

	withUserLookup(t, func(name string) (*user.User, error) {
		return nil, user.UnknownUserError(name)
	})

	_, _, err := SystemUserHandler(lyt, protocol.SystemUser{
		Name: "app",
	})
	if err == nil {
		t.Fatalf("SystemUserHandler() error = nil, want error")
	}
}

func TestLookupUID(t *testing.T) {
	withUserLookup(t, func(name string) (*user.User, error) {
		if name != "app" {
			t.Fatalf("lookup name = %q, want %q", name, "app")
		}

		return &user.User{
			Username: "app",
			Uid:      "1001",
			Gid:      "1001",
		}, nil
	})

	got, err := LookupUID("app")
	if err != nil {
		t.Fatalf("LookupUID() error = %v", err)
	}

	if got != 1001 {
		t.Fatalf("uid = %d, want %d", got, 1001)
	}
}

func TestLookupGID(t *testing.T) {
	withGroupLookup(t, func(name string) (*user.Group, error) {
		if name != "www-data" {
			t.Fatalf("lookup name = %q, want %q", name, "www-data")
		}

		return &user.Group{
			Name: "www-data",
			Gid:  "33",
		}, nil
	})

	got, err := LookupGID("www-data")
	if err != nil {
		t.Fatalf("LookupGID() error = %v", err)
	}

	if got != 33 {
		t.Fatalf("gid = %d, want %d", got, 33)
	}
}

func TestChOwnGrp(t *testing.T) {
	lyt := testUserLayout(&userRunner{})
	path := filepath.Join(lyt.Var, "gd-tools", "data")

	if err := lyt.FS.MkdirAll(path, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	withUserLookup(t, func(name string) (*user.User, error) {
		if name != "app" {
			t.Fatalf("lookup user = %q, want %q", name, "app")
		}

		return &user.User{
			Username: "app",
			Uid:      "1001",
			Gid:      "1001",
		}, nil
	})

	withGroupLookup(t, func(name string) (*user.Group, error) {
		if name != "www-data" {
			t.Fatalf("lookup group = %q, want %q", name, "www-data")
		}

		return &user.Group{
			Name: "www-data",
			Gid:  "33",
		}, nil
	})

	if err := ChOwnGrp(lyt, path, "app", "www-data"); err != nil {
		t.Fatalf("ChOwnGrp() error = %v", err)
	}
}
