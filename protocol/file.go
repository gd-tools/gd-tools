package protocol

import (
	"fmt"
	"io/fs"
)

// FileTask defines the type of file operation.
type FileTask string

const (
	FileTaskWrite   FileTask = "write"
	FileTaskTouch   FileTask = "touch"
	FileTaskMeta    FileTask = "meta"
	FileTaskCopy    FileTask = "copy"
	FileTaskSymlink FileTask = "symlink"
	FileTaskPostmap FileTask = "postmap"
	FileTaskService FileTask = "service"
	FileTaskCompose FileTask = "compose"
)

// File describes a file task to be executed on prod.
type File struct {
	Task    FileTask    `json:"task"`
	Path    string      `json:"path"`
	Content []byte      `json:"content"`
	Target  string      `json:"target"`
	Backup  bool        `json:"backup"`
	Pull    bool        `json:"pull"` // for FileTaskCompose
	Mode    fs.FileMode `json:"mode"`
	User    string      `json:"user"`
	Group   string      `json:"group"`
	Service string      `json:"service"` // optional service restart/reload
}

// String returns a short human-readable description of the file task.
func (f *File) String() string {
	if f == nil {
		return "<nil>"
	}
	return fmt.Sprintf("task=%s path=%s", f.Task, f.Path)
}

// AddFile adds a file handling task to the request.
func (req *Request) AddFile(file File) {
	if req == nil {
		return
	}
	req.Files = append(req.Files, file)
}
