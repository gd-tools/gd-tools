package transport

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

// OpenShell opens an interactive SSH shell with proper PTY handling.
func OpenShell(client *ssh.Client) error {
	if client == nil {
		panic("missing client in OpenShell()")
	}

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to open new ssh session: %w", err)
	}
	defer session.Close()

	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return fmt.Errorf("failed because stdin is not a terminal")
	}

	// Put terminal into raw mode.
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("failed to make session raw: %w", err)
	}
	defer func() {
		_ = term.Restore(fd, oldState)
	}()

	// Detect current terminal size.
	width, height, err := term.GetSize(fd)
	if err != nil || width <= 0 || height <= 0 {
		width, height = 80, 24
	}

	// Attach stdio.
	session.Stdout = os.Stdout
	session.Stderr = os.Stderr
	session.Stdin = os.Stdin

	// Request PTY with correct initial size.
	// IMPORTANT: SSH expects (rows, cols) = (height, width)
	if err := session.RequestPty("xterm-256color", height, width, ssh.TerminalModes{}); err != nil {
		return fmt.Errorf("failed to request pty: %w", err)
	}

	// Handle terminal resize events (SIGWINCH).
	resize := func() {
		w, h, err := term.GetSize(fd)
		if err == nil && w > 0 && h > 0 {
			_ = session.WindowChange(h, w)
		}
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGWINCH)
	defer func() {
		signal.Stop(sigChan)
		close(sigChan)
	}()

	go func() {
		for range sigChan {
			resize()
		}
	}()

	// Start remote shell.
	if err := session.Shell(); err != nil {
		return fmt.Errorf("failed to start shell: %w", err)
	}

	// Wait until shell exits.
	if err := session.Wait(); err != nil {
		return fmt.Errorf("failed to wait for shell: %w", err)
	}

	return nil
}
