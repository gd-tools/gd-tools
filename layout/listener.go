package layout

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

type Listener interface {
	ListenUnix(path string, uid, gid int, mode os.FileMode) (net.Listener, error)
}

type OSListener struct{}

func (OSListener) ListenUnix(path string, uid, gid int, mode os.FileMode) (net.Listener, error) {
	if err := removeStaleSocket(path); err != nil {
		return nil, err
	}

	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on %q: %w", path, err)
	}

	if err := os.Chown(path, uid, gid); err != nil {
		listener.Close()
		return nil, fmt.Errorf("chown %q: %w", path, err)
	}

	if err := os.Chmod(path, mode); err != nil {
		listener.Close()
		return nil, fmt.Errorf("chmod %q: %w", path, err)
	}

	return listener, nil
}

// removeStaleSocket removes a Unix socket if no server is listening on it.
func removeStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat %q: %w", path, err)
	}

	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("%q is not a socket", path)
	}

	conn, err := net.DialTimeout("unix", path, time.Second)
	if err == nil {
		conn.Close()
		return fmt.Errorf("socket %q is already in use", path)
	}

	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("probe socket %q: %w", path, err)
	}

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove stale socket %q: %w", path, err)
	}

	return nil
}

type NoopListener struct{}

func (NoopListener) ListenUnix(path string, uid, gid int, mode os.FileMode) (net.Listener, error) {
	return nil, fmt.Errorf("socket listening is disabled")
}

func (lyt Layout) ListenUnix(path string, uid, gid int, mode os.FileMode) (net.Listener, error) {
	return lyt.Listener.ListenUnix(path, uid, gid, mode)
}
