package agent

import (
	"errors"
	"testing"

	"github.com/gd-tools/gd-tools/layout"
)

type aptRunCall struct {
	Env  []string
	Name string
	Args []string
}

type aptRunner struct {
	calls []aptRunCall
	err   error
}

func (r *aptRunner) Run(name string, args ...string) error {
	return r.RunEnv(nil, name, args...)
}

func (r *aptRunner) RunEnv(env []string, name string, args ...string) error {
	r.calls = append(r.calls, aptRunCall{
		Env:  append([]string(nil), env...),
		Name: name,
		Args: append([]string(nil), args...),
	})
	return r.err
}

func (r *aptRunner) RunDir(dir string, name string, args ...string) error {
	return r.Run(name, args...)
}

func (r *aptRunner) RunEnvDir(env []string, dir string, name string, args ...string) error {
	return r.RunEnv(env, name, args...)
}

type aptOutputCall struct {
	Env  []string
	Name string
	Args []string
}

type aptReturner struct {
	layout.NoopReturner
	calls []aptOutputCall
	lines []string
	err   error
}

func (r *aptReturner) Output(name string, args ...string) ([]string, error) {
	return r.OutputEnv(nil, name, args...)
}

func (r *aptReturner) OutputEnv(env []string, name string, args ...string) ([]string, error) {
	r.calls = append(r.calls, aptOutputCall{
		Env:  append([]string(nil), env...),
		Name: name,
		Args: append([]string(nil), args...),
	})
	return r.lines, r.err
}

func (r *aptReturner) OutputDir(dir string, name string, args ...string) ([]string, error) {
	return r.Output(name, args...)
}

func TestAptUpdate(t *testing.T) {
	runner := &aptRunner{}
	returner := &aptReturner{
		lines: []string{
			"Reading package lists...",
			"Building dependency tree...",
			"3 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.",
		},
	}

	lyt := &layout.Layout{
		Runner:   runner,
		Returner: returner,
	}

	msg, count, err := AptUpdate(lyt)
	if err != nil {
		t.Fatalf("AptUpdate() error = %v", err)
	}

	if msg != "[ok] apt package lists are updated" {
		t.Fatalf("msg = %q", msg)
	}

	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}

	if len(runner.calls) != 1 {
		t.Fatalf("runner calls = %d, want 1", len(runner.calls))
	}

	update := runner.calls[0]
	if update.Name != "apt-get" {
		t.Fatalf("update name = %q, want apt-get", update.Name)
	}
	if !sameStringSlice(update.Args, []string{"update"}) {
		t.Fatalf("update args = %#v", update.Args)
	}
	if !sameStringSlice(update.Env, aptEnv()) {
		t.Fatalf("update env = %#v", update.Env)
	}

	if len(returner.calls) != 1 {
		t.Fatalf("returner calls = %d, want 1", len(returner.calls))
	}

	sim := returner.calls[0]
	if sim.Name != "apt-get" {
		t.Fatalf("sim name = %q, want apt-get", sim.Name)
	}
	if !sameStringSlice(sim.Args, []string{"-s", "upgrade"}) {
		t.Fatalf("sim args = %#v", sim.Args)
	}
	if !sameStringSlice(sim.Env, aptEnv()) {
		t.Fatalf("sim env = %#v", sim.Env)
	}
}

func TestAptUpdateRunError(t *testing.T) {
	wantErr := errors.New("update failed")

	lyt := &layout.Layout{
		Runner:   &aptRunner{err: wantErr},
		Returner: &aptReturner{},
	}

	_, _, err := AptUpdate(lyt)
	if err == nil {
		t.Fatal("AptUpdate() error = nil, want error")
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestAptUpdateOutputError(t *testing.T) {
	wantErr := errors.New("simulation failed")

	lyt := &layout.Layout{
		Runner:   &aptRunner{},
		Returner: &aptReturner{err: wantErr},
	}

	_, _, err := AptUpdate(lyt)
	if err == nil {
		t.Fatal("AptUpdate() error = nil, want error")
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestParseUpgraded(t *testing.T) {
	tests := []struct {
		name string
		text string
		want int
	}{
		{
			name: "three upgraded",
			text: "3 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.",
			want: 3,
		},
		{
			name: "zero upgraded",
			text: "0 upgraded, 0 newly installed, 0 to remove and 0 not upgraded.",
			want: 0,
		},
		{
			name: "empty",
			text: "",
			want: 0,
		},
		{
			name: "invalid number",
			text: "none upgraded, 0 newly installed, 0 to remove and 0 not upgraded.",
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseUpgraded(tt.text)
			if got != tt.want {
				t.Fatalf("parseUpgraded(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}

func TestAptUpgradeNoop(t *testing.T) {
	runner := &aptRunner{}
	lyt := &layout.Layout{Runner: runner}

	msg, err := AptUpgrade(lyt, 0)
	if err != nil {
		t.Fatalf("AptUpgrade() error = %v", err)
	}

	if msg != "[ok] no apt upgrade needed" {
		t.Fatalf("msg = %q", msg)
	}

	if len(runner.calls) != 0 {
		t.Fatalf("runner calls = %d, want 0", len(runner.calls))
	}
}

func TestAptUpgradeOne(t *testing.T) {
	runner := &aptRunner{}
	lyt := &layout.Layout{Runner: runner}

	msg, err := AptUpgrade(lyt, 1)
	if err != nil {
		t.Fatalf("AptUpgrade() error = %v", err)
	}

	if msg != "[do] one apt package has been upgraded" {
		t.Fatalf("msg = %q", msg)
	}

	if len(runner.calls) != 1 {
		t.Fatalf("runner calls = %d, want 1", len(runner.calls))
	}

	call := runner.calls[0]
	if call.Name != "apt-get" {
		t.Fatalf("name = %q, want apt-get", call.Name)
	}

	wantArgs := []string{
		"-y",
		"-o", "Dpkg::Options::=--force-confdef",
		"-o", "Dpkg::Options::=--force-confold",
		"-o", "APT::Get::Always-Include-Phased-Updates=true",
		"upgrade",
	}
	if !sameStringSlice(call.Args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", call.Args, wantArgs)
	}

	if !sameStringSlice(call.Env, aptEnv()) {
		t.Fatalf("env = %#v", call.Env)
	}
}

func TestAptUpgradeMany(t *testing.T) {
	runner := &aptRunner{}
	lyt := &layout.Layout{Runner: runner}

	msg, err := AptUpgrade(lyt, 7)
	if err != nil {
		t.Fatalf("AptUpgrade() error = %v", err)
	}

	if msg != "[do] 7 apt packages have been upgraded" {
		t.Fatalf("msg = %q", msg)
	}
}

func TestAptUpgradeError(t *testing.T) {
	wantErr := errors.New("upgrade failed")

	lyt := &layout.Layout{
		Runner: &aptRunner{err: wantErr},
	}

	_, err := AptUpgrade(lyt, 2)
	if err == nil {
		t.Fatal("AptUpgrade() error = nil, want error")
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestAptInstall(t *testing.T) {
	runner := &aptRunner{}
	lyt := &layout.Layout{Runner: runner}

	msg, err := AptInstall(lyt, []string{"curl", "vim"})
	if err != nil {
		t.Fatalf("AptInstall() error = %v", err)
	}

	if msg != "[ok] 2 apt packages are installed" {
		t.Fatalf("msg = %q", msg)
	}

	if len(runner.calls) != 1 {
		t.Fatalf("runner calls = %d, want 1", len(runner.calls))
	}

	call := runner.calls[0]
	if call.Name != "apt-get" {
		t.Fatalf("name = %q, want apt-get", call.Name)
	}

	wantArgs := []string{
		"-y",
		"-o", "Dpkg::Options::=--force-confdef",
		"-o", "Dpkg::Options::=--force-confold",
		"install",
		"curl",
		"vim",
	}
	if !sameStringSlice(call.Args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", call.Args, wantArgs)
	}

	if !sameStringSlice(call.Env, aptEnv()) {
		t.Fatalf("env = %#v", call.Env)
	}
}

func TestAptInstallMissingPackages(t *testing.T) {
	lyt := &layout.Layout{Runner: &aptRunner{}}

	_, err := AptInstall(lyt, nil)
	if err == nil {
		t.Fatal("AptInstall() error = nil, want error")
	}
}

func TestAptInstallError(t *testing.T) {
	wantErr := errors.New("install failed")

	lyt := &layout.Layout{
		Runner: &aptRunner{err: wantErr},
	}

	_, err := AptInstall(lyt, []string{"curl"})
	if err == nil {
		t.Fatal("AptInstall() error = nil, want error")
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func sameStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
