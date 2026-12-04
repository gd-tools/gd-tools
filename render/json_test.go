package render

import (
	"testing"
	"testing/fstest"
)

func TestJSONFromFS(t *testing.T) {
	files := fstest.MapFS{
		"templates/test.json": {
			Data: []byte(`{"name":"{{ .Name }}"}`),
		},
	}

	var got struct {
		Name string `json:"name"`
	}

	jsonFromFS(files, "templates/test.json", struct {
		Name string
	}{
		Name: "Volker",
	}, &got)

	if got.Name != "Volker" {
		t.Fatalf("expected %q, got %q", "Volker", got.Name)
	}
}

func TestJSONFromFSPanicsOnInvalidJSON(t *testing.T) {
	files := fstest.MapFS{
		"templates/broken.json": {
			Data: []byte(`{"name":`),
		},
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	var got struct {
		Name string `json:"name"`
	}

	jsonFromFS(files, "templates/broken.json", nil, &got)
}
