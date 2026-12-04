package agent

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

type composeReturner struct {
	layout.NoopReturner
	calls  []string
	failAt int
	err    error
	dir    string
}

func (r *composeReturner) OutputRawDir(dir, name string, args ...string) (string, error) {
	if dir != r.dir {
		return "", errors.New("unexpected working directory")
	}
	r.calls = append(r.calls, strings.Join(append([]string{name}, args...), " "))
	if len(r.calls) == r.failAt {
		return "  synthetic Docker diagnostic\n", r.err
	}
	return "", nil
}

func TestComposeHandlerUsesLayoutReturner(t *testing.T) {
	const pull = "docker compose pull"
	const up = "docker compose up -d"
	const build = up + " --build"
	for _, tc := range []struct {
		name        string
		pull, build bool
		failAt      int
		wantCalls   []string
		wantError   string
	}{
		{name: "start only", wantCalls: []string{up}},
		{name: "pull and build", pull: true, build: true, wantCalls: []string{pull, build}},
		{name: "failed pull stops execution", pull: true, failAt: 1, wantCalls: []string{pull}, wantError: "docker compose pull"},
		{name: "failed start propagates output", pull: true, failAt: 2, wantCalls: []string{pull, up}, wantError: "docker compose up"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			dir := lyt.DataPath("app.example.test")
			cause := errors.New("synthetic execution error")
			returner := &composeReturner{dir: dir, failAt: tc.failAt, err: cause}
			lyt.Returner = returner
			status, err := ComposeHandler(lyt, &protocol.Compose{Path: dir, Pull: tc.pull, Build: tc.build})
			if !slices.Equal(returner.calls, tc.wantCalls) {
				t.Fatalf("commands = %v, want %v", returner.calls, tc.wantCalls)
			}
			if tc.wantError == "" {
				if err != nil || len(status) != 1 || !strings.Contains(status[0], dir) {
					t.Fatalf("unexpected result: status %v, error %v", status, err)
				}
			} else if !errors.Is(err, cause) || !strings.Contains(err.Error(), tc.wantError) ||
				!strings.HasSuffix(err.Error(), ": synthetic Docker diagnostic") || len(status) != 0 {
				t.Fatalf("unexpected failure: status %v, error %v", status, err)
			}
		})
	}
}

type appComposeReturner struct {
	layout.NoopReturner
	run          func(context.Context, string, string, ...string) (string, error)
	runWithInput func(context.Context, io.Reader, string, string, ...string) (string, error)
}

func (r appComposeReturner) OutputRawDirContext(ctx context.Context, dir string, input io.Reader, name string, args ...string) (string, error) {
	if r.runWithInput != nil {
		return r.runWithInput(ctx, input, dir, name, args...)
	}
	return r.run(ctx, dir, name, args...)
}

func TestAppComposeUsesBoundedMissingOnlyStart(t *testing.T) {
	const fqdn, project = "app.example.test", "app"
	lyt := layout.Test(t.TempDir())
	var calls []string
	lyt.Returner = appComposeReturner{run: func(ctx context.Context, dir, name string, args ...string) (string, error) {
		if _, ok := ctx.Deadline(); !ok || dir != lyt.DataPath(fqdn) || name != "docker" {
			t.Fatalf("unexpected command context: %s %s %v", dir, name, args)
		}
		call := strings.Join(args, " ")
		calls = append(calls, call)
		if call == "compose config --images" {
			return "mariadb:11.4\nowncloud/ocis:8.2\n", nil
		}
		return "", nil
	}}
	status, err := ComposeHandler(lyt, &protocol.Compose{Path: lyt.DataPath(fqdn), FQDN: fqdn, Project: project})
	if err != nil || len(status) != 1 || !strings.Contains(status[0], "running or healthy") {
		t.Fatalf("unexpected result: %v, %v", status, err)
	}
	want := []string{"compose config --images", "compose up --pull missing --wait --wait-timeout 180"}
	if !slices.Equal(calls, want) {
		t.Fatalf("commands = %v, want %v", calls, want)
	}
}

func TestAppComposeFailureDiagnostics(t *testing.T) {
	const secret = "synthetic-secret"
	for _, tc := range []struct {
		name, output, ps string
		want             []string
	}{
		{"timed out", "context deadline exceeded " + secret,
			`[{"Service":"db","State":"running","Health":"starting","Command":"` + secret + `"}]`,
			[]string{"timed out", "db=running/starting", "app=not created"}},
		{"unhealthy", "container db is unhealthy " + secret,
			`{"Service":"db","State":"running","Health":"unhealthy"}` + "\n" + `{"Service":"app","State":"created"}`,
			[]string{"failed its healthcheck", "db=running/unhealthy", "app=created"}},
		{"missing service", "no such service " + secret, "[]",
			[]string{"requested service is missing", "db=not created"}},
		{"failed to inspect", "cannot connect to the docker daemon " + secret, "{invalid",
			[]string{"Docker daemon is unavailable", "container status unavailable"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			lyt.Returner = appComposeReturner{run: func(ctx context.Context, _, _ string, args ...string) (string, error) {
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("command has no deadline")
				}
				switch strings.Join(args, " ") {
				case "compose config --images":
					return "mariadb:11.4", nil
				case "compose up --pull missing --wait --wait-timeout 180":
					return tc.output, errors.New(secret)
				case "compose config --services":
					return "db\napp\n", nil
				case "compose ps --all --format json":
					return tc.ps, nil
				default:
					t.Fatalf("unexpected command %v", args)
					return "", nil
				}
			}}
			_, err := startAppCompose(lyt, lyt.DataPath("app.example.test"), "app.example.test", "myapp", false)
			if err == nil || strings.Contains(err.Error(), secret) {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, want := range append([]string{"app.example.test", "Compose project myapp"}, tc.want...) {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q is missing %q", err, want)
				}
			}
		})
	}
}

func TestAppComposeRejectsImplicitAndExplicitLatest(t *testing.T) {
	for _, image := range []string{"registry.example.test:5000/app", "app:latest", "app:latest@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		t.Run(image, func(t *testing.T) {
			lyt := layout.Test(t.TempDir())
			lyt.Returner = appComposeReturner{run: func(_ context.Context, _, _ string, args ...string) (string, error) {
				if strings.Join(args, " ") != "compose config --images" {
					t.Fatalf("unexpected command %v", args)
				}
				return image, nil
			}}
			for _, pull := range []bool{false, true} {
				if _, err := startAppCompose(lyt, lyt.DataPath("app.example.test"), "app.example.test", "myapp", pull); err == nil || !strings.Contains(err.Error(), "latest tag") {
					t.Fatalf("pull=%t: expected latest-tag error, got %v", pull, err)
				}
			}
		})
	}
}

func TestAppComposeExplicitPullUsesAlways(t *testing.T) {
	lyt := layout.Test(t.TempDir())
	dir := lyt.DataPath("app.example.test")
	var calls []string
	lyt.Returner = appComposeReturner{run: func(_ context.Context, _, _ string, args ...string) (string, error) {
		call := strings.Join(args, " ")
		calls = append(calls, call)
		if call == "compose config --images" {
			return "owncloud/ocis:8.2\napp@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", nil
		}
		return "", nil
	}}
	if _, err := ComposeHandler(lyt, &protocol.Compose{Path: dir, FQDN: "app.example.test", Project: "app", Pull: true}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"compose config --images", "compose up --pull always --wait --wait-timeout 180"}; !slices.Equal(calls, want) {
		t.Fatalf("commands = %v, want %v", calls, want)
	}
}
