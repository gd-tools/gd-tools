package render

import (
	"errors"
	"os/exec"
	"testing"
	"testing/fstest"
	"text/template"
)

type failingTemplateData struct{}

func (failingTemplateData) Fail() (string, error) {
	return "", errors.New("template execution failed")
}

func TestLoadFromFS(t *testing.T) {
	files := fstest.MapFS{
		"templates/test.txt": {
			Data: []byte("hello"),
		},
	}

	got, _ := loadFromFS(files, "templates/test.txt")

	if string(got) != "hello" {
		t.Fatalf("expected %q, got %q", "hello", string(got))
	}
}

func TestParseFromFS(t *testing.T) {
	files := fstest.MapFS{
		"templates/test.txt": {
			Data: []byte("hello {{ .Name }}"),
		},
	}

	data := struct {
		Name string
	}{
		Name: "Volker",
	}

	got := parseFromFS(files, "templates/test.txt", data)

	if string(got) != "hello Volker" {
		t.Fatalf("expected %q, got %q", "hello Volker", string(got))
	}
}

func TestParseFromFSPanicsOnInvalidTemplate(t *testing.T) {
	files := fstest.MapFS{
		"templates/broken.txt": {
			Data: []byte("hello {{ .Name "),
		},
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	_ = parseFromFS(files, "templates/broken.txt", nil)
}

func TestParseFromFSPanicsOnExecutionError(t *testing.T) {
	files := fstest.MapFS{
		"templates/failing.txt": {
			Data: []byte("{{ .Fail }}"),
		},
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	_ = parseFromFS(files, "templates/failing.txt", failingTemplateData{})
}

func TestShellQuotePreservesArgument(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"empty", ""},
		{"spaces", "  two words  "},
		{"apostrophe", "O'Brien"},
		{"double quotes and backslash", "\"quoted\" \\"},
		{"dollar and glob", "$HOME *"},
		{"newline", "first\nsecond\n"},
	}

	files := fstest.MapFS{
		"argument.sh": {Data: []byte(`printf '%s' --value={{ shellQuote . }}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script := parseFromFS(files, "argument.sh", tt.value, template.FuncMap{"shellQuote": shellQuote})
			got, err := exec.Command("/bin/sh", "-c", string(script)).Output()
			if err != nil {
				t.Fatal(err)
			}
			if want := "--value=" + tt.value; string(got) != want {
				t.Fatalf("output = %q, want %q", got, want)
			}
		})
	}
}
