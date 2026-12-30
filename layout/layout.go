package layout

import (
	"path/filepath"

	"github.com/spf13/afero"
)

// Layout defines the filesystem paths and operating system
// interfaces of the target system.
type Layout struct {
	FS afero.Fs

	Runner   Runner
	Returner Returner
	Listener Listener

	Root string
	Var  string
	Etc  string
	Bin  string
	Lib  string
	Run  string
	Proc string
}

// Prod returns the standard production filesystem layout.
func Prod() *Layout {
	return &Layout{
		FS:       afero.NewOsFs(),
		Runner:   OSRunner{},
		Returner: OSReturner{},
		Listener: OSListener{},

		Root: "/root",
		Var:  "/var",
		Etc:  "/etc",
		Bin:  "/usr/local/bin",
		Lib:  "/usr/local/lib",
		Run:  "/run",
		Proc: "/proc",
	}
}

// Test returns a test layout below the given base directory.
func Test(base string) *Layout {
	return &Layout{
		FS:       afero.NewMemMapFs(),
		Runner:   NoopRunner{},
		Returner: NoopReturner{},
		Listener: NoopListener{},

		Root: filepath.Join(base, "root"),
		Var:  filepath.Join(base, "var"),
		Etc:  filepath.Join(base, "etc"),
		Bin:  filepath.Join(base, "bin"),
		Lib:  filepath.Join(base, "lib"),
		Run:  filepath.Join(base, "run"),
		Proc: filepath.Join(base, "proc"),
	}
}
