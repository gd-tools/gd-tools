package layout

import (
	"path/filepath"
	"strings"

	"github.com/gd-tools/gd-tools/foundation"
)

// joinPath generates a path from a base and optional elements.
func joinPath(base string, paths ...string) string {
	elems := append([]string{base}, paths...)
	return filepath.Join(elems...)
}

// RootPath returns a path below the root directory.
func (lyt Layout) RootPath(paths ...string) string {
	return joinPath(lyt.Root, paths...)
}

// VarPath returns a path below the var directory.
func (lyt Layout) VarPath(paths ...string) string {
	return joinPath(lyt.Var, paths...)
}

// EtcPath returns a path below the etc directory.
func (lyt Layout) EtcPath(paths ...string) string {
	return joinPath(lyt.Etc, paths...)
}

// BinPath returns a path below the bin directory.
func (lyt Layout) BinPath(paths ...string) string {
	return joinPath(lyt.Bin, paths...)
}

// LibPath returns a path below the lib directory.
func (lyt Layout) LibPath(paths ...string) string {
	return joinPath(lyt.Lib, paths...)
}

// RunPath returns a path below the run directory.
func (lyt Layout) RunPath(paths ...string) string {
	return joinPath(lyt.Run, paths...)
}

// ProcPath returns a path below the proc directory.
func (lyt Layout) ProcPath(paths ...string) string {
	return joinPath(lyt.Proc, paths...)
}

// ToolsPath returns a path below the gd-tools base directory.
func (lyt Layout) ToolsPath(paths ...string) string {
	return joinPath(lyt.VarPath("gd-tools"), paths...)
}

// DownloadsPath returns a path below the gd-downloads directory.
func (lyt Layout) DownloadsPath(paths ...string) string {
	return joinPath(lyt.VarPath("gd-downloads"), paths...)
}

// DataPath returns a path below the gd-tools data directory.
func (lyt Layout) DataPath(paths ...string) string {
	return joinPath(lyt.ToolsPath("data"), paths...)
}

// BackupPath returns a path below the gd-tools backup directory.
func (lyt Layout) BackupPath(paths ...string) string {
	return joinPath(lyt.ToolsPath("backup"), paths...)
}

// LogsPath returns a path below the gd-tools log directory.
func (lyt Layout) LogsPath(paths ...string) string {
	return joinPath(lyt.ToolsPath("logs"), paths...)
}

// CertificatesPath returns a path for ACME certificates.
func (lyt *Layout) CertificatesPath(paths ...string) string {
	return joinPath(lyt.DataPath("certificates"), paths...)
}

// CaddyPath returns a path below the Caddy directory.
func (lyt Layout) CaddyPath(paths ...string) string {
	return joinPath(lyt.DataPath("caddy"), paths...)
}

// HooksPath returns a path below the backup hooks directory.
func (lyt Layout) HooksPath(paths ...string) string {
	return joinPath(lyt.DataPath("hooks"), paths...)
}

// VmailPath returns a path below the gd-tools vmail directory.
func (lyt Layout) VmailPath(paths ...string) string {
	return joinPath(lyt.DataPath("vmail"), paths...)
}

// MailboxesPath returns a path below the gd-tools mailboxes directory.
func (lyt Layout) MailboxesPath(paths ...string) string {
	return joinPath(lyt.VmailPath("mailboxes"), paths...)
}

// BootstrapBinary returns the path to the bootstrap binary.
func (lyt Layout) BootstrapBinary() string {
	return lyt.LibPath("gd-tools", "gd-tools-"+foundation.GetDate())
}

// BootstrapArchive returns the path to the bootstrap archive.
func (lyt Layout) BootstrapArchive() string {
	return lyt.LibPath("gd-tools", "gd-tools-"+foundation.GetDate()+".tar")
}

// ServicePath returns the path to a systemd service file.
func (lyt Layout) ServicePath(name string) string {
	return lyt.EtcPath("systemd", "system", name)
}

// CaddySitesDir returns the Caddy sites directory.
func (lyt Layout) CaddySitesDir() string {
	return lyt.EtcPath("caddy", "sites")
}

// CaddySitePath returns the path to a Caddy site config.
func (lyt Layout) CaddySitePath(name string) string {
	name = strings.TrimSuffix(name, ".caddy")
	return filepath.Join(lyt.CaddySitesDir(), name+".caddy")
}

// CaddyTLSPath returns the path to the Caddy TLS certificates.
func (lyt Layout) CaddyTLSPath(parts ...string) string {
	return joinPath(lyt.EtcPath("caddy", "tls"), parts...)
}

// CaddySitesPath returns the path to the Caddy sites configuration.
func (lyt Layout) CaddySitesPath(parts ...string) string {
	return joinPath(lyt.EtcPath("caddy", "sites"), parts...)
}

// LibStatePath returns the path to persistent state.
func (lyt Layout) LibStatePath(parts ...string) string {
	return joinPath(lyt.VarPath("lib", "gd-tools"), parts...)
}
