package protocol

import (
	"reflect"
	"testing"
)

func TestBuilderAddInsertAppend(t *testing.T) {
	var bld Builder

	bld.Add("b")
	bld.Insert("a")
	bld.Append("c", "d")

	want := []string{"a", "b", "c", "d"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderContains(t *testing.T) {
	var bld Builder

	bld.Append("a", "b")

	if !bld.Contains("a") {
		t.Fatal("expected buffer to contain a")
	}
	if bld.Contains("x") {
		t.Fatal("did not expect buffer to contain x")
	}
}

func TestBuilderEnsure(t *testing.T) {
	var bld Builder

	bld.Add("a")
	bld.Ensure("b")
	bld.Ensure("a")

	want := []string{"a", "b"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderAddf(t *testing.T) {
	var bld Builder

	bld.Addf("value=%d", 42)

	want := []string{"value=42"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderLinesReturnsCopy(t *testing.T) {
	var bld Builder
	bld.Add("a")

	lines := bld.Lines()
	lines[0] = "x"

	want := []string{"a"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("internal lines must not be modified: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderSort(t *testing.T) {
	var bld Builder
	bld.Append("c", "a", "b")

	bld.Sort()

	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderUnique(t *testing.T) {
	var bld Builder
	bld.Append("b", "", "a", "b", "a", "c", "")

	bld.Unique()

	want := []string{"b", "a", "c"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderNormalize(t *testing.T) {
	var bld Builder
	bld.Append("b", "", "a", "b", "c", "a")

	bld.Normalize()

	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderNormalizeWithFirst(t *testing.T) {
	var bld Builder
	bld.Append("b", "", "a", "b", "c", "a")

	bld.NormalizeWithFirst("z")

	want := []string{"z", "a", "b", "c"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderNormalizeWithFirstExisting(t *testing.T) {
	var bld Builder
	bld.Append("b", "a", "c", "a")

	bld.NormalizeWithFirst("b")

	want := []string{"b", "a", "c"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderNormalizeWithFirstEmpty(t *testing.T) {
	var bld Builder
	bld.Append("b", "", "a", "b", "c")

	bld.NormalizeWithFirst("")

	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(bld.Lines(), want) {
		t.Fatalf("unexpected lines: got %v want %v", bld.Lines(), want)
	}
}

func TestBuilderIsEqual(t *testing.T) {
	a := &Builder{}
	b := &Builder{}
	c := &Builder{}

	a.Append("a", "b")
	b.Append("a", "b")
	c.Append("b", "a")

	if !a.IsEqual(b) {
		t.Fatal("expected buffers to be equal")
	}
	if a.IsEqual(c) {
		t.Fatal("expected buffers to be different")
	}
	if a.IsEqual(nil) {
		t.Fatal("expected buffer and nil to be different")
	}
}

func TestBuilderString(t *testing.T) {
	var bld Builder
	bld.Append("a", "b")

	got := bld.String()
	want := "a\nb\n"

	if got != want {
		t.Fatalf("unexpected text: got %q want %q", got, want)
	}
}

func TestBuilderStringEmpty(t *testing.T) {
	var bld Builder

	got := bld.String()
	want := ""

	if got != want {
		t.Fatalf("unexpected text: got %q want %q", got, want)
	}
}
