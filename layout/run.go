package layout

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Runner interface {
	Run(name string, args ...string) error
	RunEnv(env []string, name string, args ...string) error
	RunDir(dir string, name string, args ...string) error
	RunEnvDir(env []string, dir string, name string, args ...string) error
}

type Returner interface {
	Output(name string, args ...string) ([]string, error)
	OutputEnv(env []string, name string, args ...string) ([]string, error)
	OutputDir(dir string, name string, args ...string) ([]string, error)
	OutputRawDirContext(ctx context.Context, dir string, input io.Reader, name string, args ...string) (string, error)
	OutputRawDir(dir string, name string, args ...string) (string, error)
}

type OSRunner struct{}

func (OSRunner) Run(name string, args ...string) error {
	return OSRunner{}.RunEnv(nil, name, args...)
}

func (OSRunner) RunEnv(env []string, name string, args ...string) error {
	return OSRunner{}.run("", env, name, args...)
}

func (OSRunner) RunDir(dir string, name string, args ...string) error {
	return OSRunner{}.run(dir, nil, name, args...)
}

func (OSRunner) RunEnvDir(env []string, dir string, name string, args ...string) error {
	return OSRunner{}.run(dir, env, name, args...)
}

func (OSRunner) run(dir string, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), env...), "LC_ALL=C")

	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}

	return nil
}

type OSReturner struct{}

func (OSReturner) Output(name string, args ...string) ([]string, error) {
	return OSReturner{}.OutputEnv(nil, name, args...)
}

func (OSReturner) OutputEnv(env []string, name string, args ...string) ([]string, error) {
	return OSReturner{}.output("", env, name, args...)
}

func (OSReturner) OutputDir(dir string, name string, args ...string) ([]string, error) {
	return OSReturner{}.output(dir, nil, name, args...)
}

func (OSReturner) OutputRawDir(dir string, name string, args ...string) (string, error) {
	return OSReturner{}.outputRaw(dir, nil, name, args...)
}

func (OSReturner) output(dir string, env []string, name string, args ...string) ([]string, error) {
	out, err := OSReturner{}.outputRaw(dir, env, name, args...)
	value := strings.TrimRight(out, "\n")
	if value == "" {
		return nil, err
	}
	return strings.Split(value, "\n"), err
}

func (OSReturner) OutputRawDirContext(ctx context.Context, dir string, input io.Reader, name string, args ...string) (string, error) {
	return OSReturner{}.outputRawContext(ctx, dir, nil, input, name, args...)
}

func (OSReturner) outputRaw(dir string, env []string, name string, args ...string) (string, error) {
	return OSReturner{}.outputRawContext(context.Background(), dir, env, nil, name, args...)
}

func (OSReturner) outputRawContext(ctx context.Context, dir string, env []string, input io.Reader, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = input
	if _, ok := ctx.Deadline(); ok {
		cmd.WaitDelay = time.Second
	}
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), env...), "LC_ALL=C")

	out, err := cmd.CombinedOutput()
	return string(out), err
}

type NoopRunner struct{}

func (NoopRunner) Run(name string, args ...string) error {
	return nil
}

func (NoopRunner) RunEnv(env []string, name string, args ...string) error {
	return nil
}

func (NoopRunner) RunDir(dir string, name string, args ...string) error {
	return nil
}

func (NoopRunner) RunEnvDir(env []string, dir string, name string, args ...string) error {
	return nil
}

type NoopReturner struct{}

func (NoopReturner) Output(name string, args ...string) ([]string, error) {
	return nil, nil
}

func (NoopReturner) OutputEnv(env []string, name string, args ...string) ([]string, error) {
	return nil, nil
}

func (NoopReturner) OutputDir(dir string, name string, args ...string) ([]string, error) {
	return nil, nil
}

func (NoopReturner) OutputRawDirContext(_ context.Context, dir string, _ io.Reader, name string, args ...string) (string, error) {
	return NoopReturner{}.OutputRawDir(dir, name, args...)
}

func (NoopReturner) OutputRawDir(dir string, name string, args ...string) (string, error) {
	return "", nil
}

func (lyt Layout) RunCommand(name string, args ...string) error {
	return lyt.Runner.Run(name, args...)
}

func (lyt Layout) RunCommandEnv(env []string, name string, args ...string) error {
	return lyt.Runner.RunEnv(env, name, args...)
}

func (lyt Layout) RunCommandDir(dir string, name string, args ...string) error {
	return lyt.Runner.RunDir(dir, name, args...)
}

func (lyt Layout) RunCommandEnvDir(env []string, dir string, name string, args ...string) error {
	return lyt.Runner.RunEnvDir(env, dir, name, args...)
}

func (lyt Layout) OutputCommand(name string, args ...string) ([]string, error) {
	return lyt.Returner.Output(name, args...)
}

func (lyt Layout) OutputCommandEnv(env []string, name string, args ...string) ([]string, error) {
	return lyt.Returner.OutputEnv(env, name, args...)
}

func (lyt Layout) OutputCommandDir(dir string, name string, args ...string) ([]string, error) {
	return lyt.Returner.OutputDir(dir, name, args...)
}

// OutputCommandRaw returns the combined output unchanged, even on failure.
func (lyt Layout) OutputCommandRaw(name string, args ...string) (string, error) {
	return lyt.OutputCommandRawDir("", name, args...)
}

// OutputCommandRawDir returns the combined output from the given directory.
func (lyt Layout) OutputCommandRawDir(dir string, name string, args ...string) (string, error) {
	return lyt.Returner.OutputRawDir(dir, name, args...)
}

func (lyt Layout) OutputCommandRawDirContext(ctx context.Context, dir string, input io.Reader, name string, args ...string) (string, error) {
	return lyt.Returner.OutputRawDirContext(ctx, dir, input, name, args...)
}
