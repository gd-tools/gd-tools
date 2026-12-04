package protocol

import (
	"strings"
	"testing"
)

func TestFileTaskAndJSON(t *testing.T) {
	file := File{Task: FileTaskWrite, Path: "/example", Content: []byte("test"), Mode: 0o600, Service: "caddy"}
	var req Request
	req.AddFile(file)
	if len(req.Files) != 1 || req.Files[0].String() != "task=write path=/example" || strings.Contains(req.Files[0].String(), "test") {
		t.Fatal("unexpected file task")
	}
	assertWireJSON(t, file, &File{}, `{"task":"write","path":"/example","content":"dGVzdA==","target":"","backup":false,"mode":384,"user":"","group":"","service":"caddy"}`)
	var missingFile *File
	if missingFile.String() != "<nil>" {
		t.Error("unexpected nil file description")
	}
	var missing *Request
	missing.AddFile(file)
}
