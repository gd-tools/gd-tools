package protocol

import (
	"errors"
	"reflect"
	"testing"
)

type fakeRun struct {
	calls []fakeCall
	fail  map[string]error
}

type fakeCall struct {
	Name string
	Args []string
}

func (r *fakeRun) Run(name string, args ...string) error {
	r.calls = append(r.calls, fakeCall{
		Name: name,
		Args: append([]string(nil), args...),
	})

	if r.fail != nil {
		if err := r.fail[name+" "+joinArgs(args)]; err != nil {
			return err
		}
	}

	return nil
}

func joinArgs(args []string) string {
	out := ""
	for i, arg := range args {
		if i > 0 {
			out += " "
		}
		out += arg
	}
	return out
}

func TestValidateWithoutTestDoesNothing(t *testing.T) {
	r := &fakeRun{}
	svc := &Service{Name: "postsrsd"}

	if err := svc.Validate(r); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if len(r.calls) != 0 {
		t.Fatalf("expected no calls, got %#v", r.calls)
	}
}

func TestDaemonReload(t *testing.T) {
	r := &fakeRun{}

	if err := DaemonReload(r); err != nil {
		t.Fatalf("DaemonReload failed: %v", err)
	}

	want := []fakeCall{
		{Name: "systemctl", Args: []string{"daemon-reload"}},
	}

	if !reflect.DeepEqual(r.calls, want) {
		t.Fatalf("unexpected calls:\ngot  %#v\nwant %#v", r.calls, want)
	}
}

func TestEnableNow(t *testing.T) {
	r := &fakeRun{}
	svc := &Service{Name: "caddy"}

	if err := svc.EnableNow(r); err != nil {
		t.Fatalf("EnableNow failed: %v", err)
	}

	want := []fakeCall{
		{Name: "systemctl", Args: []string{"enable", "caddy", "--now"}},
		{Name: "systemctl", Args: []string{"restart", "caddy"}},
	}

	if !reflect.DeepEqual(r.calls, want) {
		t.Fatalf("unexpected calls:\ngot  %#v\nwant %#v", r.calls, want)
	}
}

func TestReloadOrRestartReloadSuccess(t *testing.T) {
	r := &fakeRun{}
	svc := &Service{Name: "caddy"}

	if _, err := svc.ReloadOrRestart(r); err != nil {
		t.Fatalf("ReloadOrRestart failed: %v", err)
	}

	want := []fakeCall{
		{Name: "systemctl", Args: []string{"reload", "caddy"}},
	}

	if !reflect.DeepEqual(r.calls, want) {
		t.Fatalf("unexpected calls:\ngot  %#v\nwant %#v", r.calls, want)
	}
}

func TestReloadOrRestartFallsBackToRestart(t *testing.T) {
	r := &fakeRun{
		fail: map[string]error{
			"systemctl reload caddy": errors.New("reload failed"),
		},
	}
	svc := &Service{Name: "caddy"}

	if _, err := svc.ReloadOrRestart(r); err != nil {
		t.Fatalf("ReloadOrRestart failed: %v", err)
	}

	want := []fakeCall{
		{Name: "systemctl", Args: []string{"reload", "caddy"}},
		{Name: "systemctl", Args: []string{"restart", "caddy"}},
	}

	if !reflect.DeepEqual(r.calls, want) {
		t.Fatalf("unexpected calls:\ngot  %#v\nwant %#v", r.calls, want)
	}
}
