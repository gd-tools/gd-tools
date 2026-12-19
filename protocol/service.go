package protocol

import (
	"fmt"
	"strings"
)

var AlwaysRestart = []string{
	"opendkim",
	"postsrsd",
}

// Service describes a systemd service and its optional validation command.
//
// Name is the systemd unit name, for example "caddy" or "postfix".
// Test is an optional command line used to validate the service configuration.
type Service struct {
	Name string   `json:"name"`
	Test []string `json:"test"`
}

// ServiceList contains all services requested by Dev and executed on Prod.
type ServiceList struct {
	Services []Service `json:"services"`
}

// Runner executes system commands.
//
// Production code should implement this with os/exec.
// Tests can use a fake runner.
type Runner interface {
	Run(name string, args ...string) error
}

// Ensure adds a service if it is not already present.
func (list *ServiceList) Ensure(name string, test []string) {
	if list == nil || name == "" {
		return
	}

	for _, svc := range list.Services {
		if svc.Name == name {
			return
		}
	}

	list.Services = append(list.Services, Service{
		Name: name,
		Test: test,
	})
}

// Names returns a list of requested services.
func (list *ServiceList) Names() string {
	var names []string

	for _, svc := range list.Services {
		names = append(names, svc.Name)
	}

	return strings.Join(names, ", ")
}

// Validate runs the optional validation command.
func (svc *Service) Validate(r Runner) error {
	if svc == nil {
		return fmt.Errorf("missing Service")
	}
	if r == nil {
		return fmt.Errorf("missing Runner")
	}
	if len(svc.Test) == 0 {
		return nil
	}

	return r.Run(svc.Test[0], svc.Test[1:]...)
}

// DaemonReload reloads the systemd unit cache.
func DaemonReload(r Runner) error {
	if r == nil {
		return fmt.Errorf("missing Runner")
	}

	return r.Run("systemctl", "daemon-reload")
}

// EnableNow enables and starts the service.
func (svc *Service) EnableNow(r Runner) error {
	if svc == nil {
		return fmt.Errorf("missing Service")
	}
	if r == nil {
		return fmt.Errorf("missing Runner")
	}
	if svc.Name == "" {
		return fmt.Errorf("missing service name")
	}

	if err := r.Run("systemctl", "enable", svc.Name, "--now"); err != nil {
		return fmt.Errorf("failed to enable %s: %w", svc.Name, err)
	}

	if err := r.Run("systemctl", "restart", svc.Name); err != nil {
		return fmt.Errorf("failed to (re)start %s: %w", svc.Name, err)
	}

	return nil
}

// ReloadOrRestart reloads the service if possible, otherwise restarts it.
func (svc *Service) ReloadOrRestart(r Runner) (string, error) {
	if svc == nil {
		return "", fmt.Errorf("missing Service")
	}
	if r == nil {
		return "", fmt.Errorf("missing Runner")
	}
	if svc.Name == "" {
		return "", fmt.Errorf("missing service name")
	}

	tryReload := true
	for _, check := range AlwaysRestart {
		if check == svc.Name {
			tryReload = false
			break
		}
	}

	if tryReload {
		var err error
		if svc.Name == "caddy" {
			err = r.Run("caddy", "reload", "--config", "/etc/caddy/Caddyfile", "--force")
		} else {
			err = r.Run("systemctl", "reload", svc.Name)
		}
		if err == nil {
			return "reloaded", nil
		}
	}

	if err := r.Run("systemctl", "restart", svc.Name); err != nil {
		return "", fmt.Errorf("failed to reload or restart %s: %w", svc.Name, err)
	}

	return "restarted", nil
}
