package protocol

import "testing"

func TestAddDirectoryReplacesMetadataForSamePath(t *testing.T) {
	var req Request
	req.AddDirectory(Directory{Path: "/example/first", User: "old", Group: "staff"})
	req.AddDirectory(Directory{Path: "/example/second", User: "second"})
	want := Directory{Path: "/example/first", Target: "/extract", User: "new", DirMode: 0o750, FileMode: 0o640, Recursive: true}
	req.AddDirectory(want)
	if len(req.Directories) != 2 || req.Directories[0] != want || req.Directories[1].Path != "/example/second" {
		t.Errorf("directory tasks = %+v", req.Directories)
	}
	want.Recursive = false
	req.AddDirectory(want)
	if req.Directories[0] != want {
		t.Error("replacement did not clear Recursive")
	}
	var missing *Request
	missing.AddDirectory(want)
}
