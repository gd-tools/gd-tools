package layout

import (
	"io/fs"

	"github.com/spf13/afero"
)

func (lyt Layout) Chmod(path string, mode fs.FileMode) error {
	return lyt.FS.Chmod(path, mode)
}

func (lyt Layout) Create(path string) (afero.File, error) {
	return lyt.FS.Create(path)
}

func (lyt Layout) Exists(path string) (bool, error) {
	return afero.Exists(lyt.FS, path)
}

func (lyt Layout) Mkdir(path string, perm fs.FileMode) error {
	return lyt.FS.Mkdir(path, perm)
}

func (lyt Layout) MkdirAll(path string, perm fs.FileMode) error {
	return lyt.FS.MkdirAll(path, perm)
}

func (lyt Layout) Open(path string) (afero.File, error) {
	return lyt.FS.Open(path)
}

func (lyt Layout) ReadDir(path string) ([]fs.FileInfo, error) {
	return afero.ReadDir(lyt.FS, path)
}

func (lyt Layout) ReadFile(path string) ([]byte, error) {
	return afero.ReadFile(lyt.FS, path)
}

func (lyt Layout) Remove(path string) error {
	return lyt.FS.Remove(path)
}

func (lyt Layout) RemoveAll(path string) error {
	return lyt.FS.RemoveAll(path)
}

func (lyt Layout) Rename(oldname, newname string) error {
	return lyt.FS.Rename(oldname, newname)
}

func (lyt Layout) Stat(path string) (fs.FileInfo, error) {
	return lyt.FS.Stat(path)
}

func (lyt Layout) WriteFile(path string, data []byte, perm fs.FileMode) error {
	return afero.WriteFile(lyt.FS, path, data, perm)
}
