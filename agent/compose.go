package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

// ComposeHandler pulls/builds and starts Docker containers.
func ComposeHandler(lyt *layout.Layout, cmp *protocol.Compose) ([]string, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if cmp == nil {
		return nil, fmt.Errorf("missing Compose in ComposeHandler()")
	}
	if cmp.Path == "" {
		return nil, fmt.Errorf("missing Path in ComposeHandler()")
	}

	if cmp.FQDN != "" {
		return startAppCompose(lyt, cmp.Path, cmp.FQDN, cmp.Project, cmp.Pull)
	}

	if cmp.Pull {
		out, err := lyt.OutputCommandRawDir(cmp.Path, "docker", "compose", "pull")
		if err != nil {
			return nil, fmt.Errorf("docker compose pull: %w: %s", err, strings.TrimSpace(out))
		}
	}

	args := []string{"compose", "up", "-d"}
	if cmp.Build {
		args = append(args, "--build")
	}

	out, err := lyt.OutputCommandRawDir(cmp.Path, "docker", args...)
	if err != nil {
		return nil, fmt.Errorf("docker compose up: %w: %s", err, strings.TrimSpace(out))
	}

	result := []string{
		fmt.Sprintf("[ok] Docker Compose %q is running", cmp.Path),
	}

	return result, nil
}

// startAppCompose waits for the stack services to be running or healthy.
// Application-specific readiness and configuration belong to their handlers.
func startAppCompose(lyt *layout.Layout, dir, fqdn, project string, pull bool) ([]string, error) {
	if project == "" {
		return nil, fmt.Errorf("app %s: missing Compose project", fqdn)
	}

	ctx, cancel := context.WithTimeout(context.Background(), protocol.AppComposeTimeout)
	defer cancel()

	// A versioned tag is required in both pull modes. Compose can refresh
	// the literal latest tag even with the missing policy.
	images, err := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "config", "--images")
	if err != nil || ctx.Err() != nil {
		return nil, appComposeError(lyt, dir, fqdn, project, "inspect Compose images", ctx.Err(), images, err)
	}
	for _, image := range strings.Split(strings.TrimSpace(images), "\n") {
		ref, _, digested := strings.Cut(strings.TrimSpace(image), "@")
		_, tag, _ := strings.Cut(ref[strings.LastIndex(ref, "/")+1:], ":")
		if tag == "latest" || (tag == "" && !digested) {
			return nil, fmt.Errorf("app %s (Compose project %s): an image uses an implicit or explicit latest tag; configure a version tag", fqdn, project)
		}
	}

	policy := "missing"
	if pull {
		policy = "always"
	}

	const waitSeconds = "180"
	args := []string{"compose", "up", "--pull", policy, "--wait", "--wait-timeout", waitSeconds}
	out, err := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", args...)
	if err != nil || ctx.Err() != nil {
		return nil, appComposeError(lyt, dir, fqdn, project, "start Compose services", ctx.Err(), out, err)
	}
	return []string{fmt.Sprintf("[ok] %s (Compose project %s): containers are running or healthy", fqdn, project)}, nil
}

type composeServiceStatus struct {
	Service  string
	State    string
	Health   string
	ExitCode int
}

var composeServiceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

func appComposeError(lyt *layout.Layout, dir, fqdn, project string, action string, ctxErr error, output string, cause error) error {
	// Compose output and container logs can contain credentials. Report only
	// recognized failure classes and whitelisted fields from compose ps.
	output = strings.ToLower(output)
	reason := "Docker command failed"
	switch {
	case errors.Is(ctxErr, context.DeadlineExceeded), strings.Contains(output, "deadline exceeded"), strings.Contains(output, "timed out"), strings.Contains(output, "timeout"):
		reason = "timed out waiting for Docker or container readiness"
	case strings.Contains(output, "no such service"):
		reason = "requested service is missing from the Compose configuration"
	case strings.Contains(output, "unhealthy"):
		reason = "a container failed its healthcheck"
	case strings.Contains(output, "exited"):
		reason = "a container exited"
	case strings.Contains(output, "pull access denied"), strings.Contains(output, "unauthorized"), strings.Contains(output, "manifest unknown"):
		reason = "an image could not be pulled"
	case strings.Contains(output, "address already in use"), strings.Contains(output, "port is already allocated"):
		reason = "a published port is already in use"
	case strings.Contains(output, "cannot connect to the docker daemon"):
		reason = "Docker daemon is unavailable"
	case strings.Contains(output, "unknown flag") && strings.Contains(output, "--wait"):
		reason = "the installed Docker Compose plugin does not support bounded startup waiting"
	}
	var exitErr *exec.ExitError
	if errors.As(cause, &exitErr) {
		reason += fmt.Sprintf(" (exit code %d)", exitErr.ExitCode())
	}
	status := appComposeStatus(lyt, dir)
	return fmt.Errorf("app %s (Compose project %s): %s: %s; services: %s", fqdn, project, action, reason, status)
}

func appComposeStatus(lyt *layout.Layout, dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var services []string
	out, err := lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "config", "--services")
	if err == nil {
		services = strings.Fields(out)
	}
	out, err = lyt.OutputCommandRawDirContext(ctx, dir, nil, "docker", "compose", "ps", "--all", "--format", "json")
	if err != nil {
		return "container status unavailable"
	}
	statuses, err := decodeComposeStatus(out)
	if err != nil {
		return "container status unavailable"
	}

	var lines []string
	var seen []string
	for _, status := range statuses {
		if !composeServiceName.MatchString(status.Service) {
			continue
		}
		seen = append(seen, status.Service)
		state := "unknown"
		switch status.State {
		case "created", "running", "paused", "restarting", "removing", "exited", "dead":
			state = status.State
		}
		switch status.Health {
		case "starting", "healthy", "unhealthy":
			state += "/" + status.Health
		}
		if status.State == "exited" || status.State == "dead" {
			state += fmt.Sprintf(" (exit code %d)", status.ExitCode)
		}
		lines = append(lines, status.Service+"="+state)
	}
	for _, service := range services {
		if composeServiceName.MatchString(service) && !slices.Contains(seen, service) {
			lines = append(lines, service+"=not created")
		}
	}
	if len(lines) == 0 {
		return "no containers reported"
	}
	slices.Sort(lines)
	return strings.Join(lines, ", ")
}

func decodeComposeStatus(out string) ([]composeServiceStatus, error) {
	// Compose releases have used both JSON arrays and newline-delimited objects.
	var statuses []composeServiceStatus
	if strings.HasPrefix(strings.TrimSpace(out), "[") {
		err := json.Unmarshal([]byte(out), &statuses)
		return statuses, err
	}
	decoder := json.NewDecoder(strings.NewReader(out))
	for {
		var status composeServiceStatus
		if err := decoder.Decode(&status); err != nil {
			if errors.Is(err, io.EOF) {
				return statuses, nil
			}
			return nil, err
		}
		statuses = append(statuses, status)
	}
}
