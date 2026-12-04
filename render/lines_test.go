package render

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestLinesFromFS(t *testing.T) {
	files := fstest.MapFS{
		"templates/test.txt": {
			Data: []byte(`
# comment
alpha

 beta

# another comment
gamma
`),
		},
	}

	got := linesFromFS(files, "templates/test.txt", "#", nil)

	want := []string{
		"alpha",
		"beta",
		"gamma",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestLinesFromFSWithoutComments(t *testing.T) {
	files := fstest.MapFS{
		"templates/test.txt": {
			Data: []byte(`
# comment
alpha
`),
		},
	}

	got := linesFromFS(files, "templates/test.txt", "", nil)

	want := []string{
		"# comment",
		"alpha",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestLinesFromFSPanicsOnMissingTemplate(t *testing.T) {
	files := fstest.MapFS{}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	_ = linesFromFS(files, "templates/missing.txt", "#", nil)
}
