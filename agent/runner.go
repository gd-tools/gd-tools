package agent

import (
	"bytes"
	"fmt"
	"os/exec"
	"os/user"
	"strconv"
	"syscall"

	"github.com/gd-tools/gd-tools/protocol"
)

// RunAs runs command as the given system user in the given directory.
//
// The current process must usually run as root, otherwise changing UID/GID
// will fail with "operation not permitted". gd-tools runs as root.
func RunAs(userName, dir, command string, args ...string) (*protocol.Builder, error) {
	if userName == "" {
		return nil, fmt.Errorf("missing user name in RunAs()")
	}
	if dir == "" {
		return nil, fmt.Errorf("missing dir in RunAs()")
	}
	if command == "" {
		return nil, fmt.Errorf("missing command in RunAs()")
	}

	usr, err := user.Lookup(userName)
	if err != nil {
		return nil, fmt.Errorf("lookup user %q failed: %w", userName, err)
	}

	uid, err := strconv.ParseUint(usr.Uid, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid uid %q for user %q: %w", usr.Uid, userName, err)
	}

	gid, err := strconv.ParseUint(usr.Gid, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid gid %q for user %q: %w", usr.Gid, userName, err)
	}

	cmd := exec.Command(command, args...)
	cmd.Dir = dir

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{
			Uid: uint32(uid),
			Gid: uint32(gid),
		},
	}

	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return nil, fmt.Errorf("%w: %s", err, stderr.String())
		}
		return nil, err
	}

	bld, err := protocol.NewBuilderFromBytes(stdout.Bytes())
	if err != nil {
		return nil, fmt.Errorf("parse command output: %w", err)
	}

	return bld, nil
}
