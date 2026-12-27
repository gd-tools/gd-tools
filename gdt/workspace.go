package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// lockWorkspace protects the entire load, modify, and save cycle across CLI processes.
// Lock the directory inode because organization.json is replaced by atomic rename.
func lockWorkspace() (*os.File, error) {
	dir, err := os.Open(".")
	if err != nil {
		return nil, fmt.Errorf("open working directory: %w", err)
	}

	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = dir.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, fmt.Errorf("another gdt command is running in this working directory")
		}
		return nil, fmt.Errorf("lock working directory: %w", err)
	}

	return dir, nil
}
