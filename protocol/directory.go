package protocol

import (
	"io/fs"
)

// Directory describes a directory and its access and ownership.
// If Target is present, then Path is to be extracted to Target.
type Directory struct {
	Path      string      `json:"path"`
	Target    string      `json:"target"`
	DirMode   fs.FileMode `json:"dir_mode"`
	FileMode  fs.FileMode `json:"file_mode"`
	User      string      `json:"user"`
	Group     string      `json:"group"`
	Recursive bool        `json:"recursive"`
}

// AddDirectory adds a directory creation task to the request.
func (req *Request) AddDirectory(dir Directory) {
	if req == nil {
		return
	}

	for i := range req.Directories {
		if req.Directories[i].Path == dir.Path {
			req.Directories[i] = dir
			return
		}
	}

	req.Directories = append(req.Directories, dir)
}
