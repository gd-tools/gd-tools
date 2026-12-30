package layout

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Runner interface {
	Run(name string, args ...string) error
	RunEnv(env []string, name string, args ...string) error
	RunDir(dir string, name string, args ...string) error
	RunEnvDir(env []string, dir string, name string, args ...string) error
}

type OSRunner struct{}

func (OSRunner) Run(name string, args ...string) error {
	return OSRunner{}.run("", nil, name, args...)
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
