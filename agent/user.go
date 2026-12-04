package agent

import (
	"fmt"
	"os/user"
	"strconv"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
)

var (
	userLookup  = user.Lookup
	groupLookup = user.LookupGroup
)

// SystemUserHandler creates or updates a system user.
func SystemUserHandler(lyt *layout.Layout, uIn protocol.SystemUser) (string, protocol.UserID, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	var userID protocol.UserID

	if uIn.Name == "" {
		return "", userID, fmt.Errorf("missing user in SystemUserHandler()")
	}

	usr, err := userLookup(uIn.Name)
	if err == nil {
		userID = protocol.UserID{
			Name: usr.Username,
			UID:  usr.Uid,
			GID:  usr.Gid,
		}
		return fmt.Sprintf("[ok] user %q exists", uIn.Name), userID, nil
	}

	args := []string{}

	if uIn.System {
		args = append(args, "--system")
	}

	if uIn.HomeDir != "" {
		args = append(args, "--home", uIn.HomeDir)
		args = append(args, "--create-home")
	}

	if uIn.Shell != "" {
		args = append(args, "--shell", uIn.Shell)
	}

	if uIn.Comment != "" {
		args = append(args, "--comment", uIn.Comment)
	}

	if len(uIn.Groups) > 0 {
		args = append(args, "--groups", strings.Join(uIn.Groups, ","))
	}

	args = append(args, uIn.Name)

	if err := lyt.RunCommand("useradd", args...); err != nil {
		return "", userID, fmt.Errorf("useradd %q: %w", uIn.Name, err)
	}

	usr, err = userLookup(uIn.Name)
	if err == nil {
		userID = protocol.UserID{
			Name: usr.Username,
			UID:  usr.Uid,
			GID:  usr.Gid,
		}
		return fmt.Sprintf("[do] user %q has been created", uIn.Name), userID, nil
	}

	return "", userID, fmt.Errorf("user %q was created but not found", uIn.Name)
}

// LookupUID resolves a user name to its UID.
func LookupUID(name string) (int, error) {
	if uid, err := strconv.Atoi(name); err == nil {
		if uid < 0 {
			return 0, fmt.Errorf("invalid UID %q", name)
		}
		return uid, nil
	}

	if name == "" {
		return -1, fmt.Errorf("missing name in LookupUID()")
	}

	usr, err := userLookup(name)
	if err != nil {
		return -1, err
	}

	id, err := strconv.Atoi(usr.Uid)
	if err != nil {
		return -1, err
	}

	return id, nil
}

// LookupGID resolves a group name to its GID.
func LookupGID(name string) (int, error) {
	if gid, err := strconv.Atoi(name); err == nil {
		if gid < 0 {
			return 0, fmt.Errorf("invalid GID %q", name)
		}
		return gid, nil
	}

	if name == "" {
		return -1, fmt.Errorf("missing name in LookupGID()")
	}

	grp, err := groupLookup(name)
	if err != nil {
		return -1, err
	}

	id, err := strconv.Atoi(grp.Gid)
	if err != nil {
		return -1, err
	}

	return id, nil
}

// ChOwnGrp sets owner and group for a path.
func ChOwnGrp(lyt *layout.Layout, path, owner, group string) error {
	if lyt == nil {
		lyt = layout.Prod()
	}

	if path == "" {
		return fmt.Errorf("missing path in ChOwnGrp()")
	}

	uid := -1
	gid := -1
	var err error

	if owner != "" {
		if uid, err = LookupUID(owner); err != nil {
			return err
		}
	}

	if group != "" {
		if gid, err = LookupGID(group); err != nil {
			return err
		}
	}

	if err := lyt.FS.Chown(path, uid, gid); err != nil {
		return fmt.Errorf("chown %q: %w", path, err)
	}

	return nil
}
