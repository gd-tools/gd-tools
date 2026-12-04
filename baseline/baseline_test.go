package baseline

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestLoadBaseline(t *testing.T) {
	bl, err := LoadBaseline(DefaultBaseline)
	if err != nil {
		t.Fatal(err)
	}
	if bl.Name != DefaultBaseline || bl.Ubuntu == "" || len(bl.CommonPackages) == 0 {
		t.Fatalf("incomplete default baseline: %+v", bl)
	}
	_, release, err := FindRelease("postsrsd", bl.PostSRSd)
	if err != nil {
		t.Fatal(err)
	}
	if bl.PostSRSd == "" || release.Number != bl.PostSRSd || release.Download.Filename == "" {
		t.Errorf("invalid pinned PostSRSd release: %+v", release)
	}

	bl, err = LoadBaseline("unknown-baseline")
	if bl != nil || err == nil || !strings.Contains(err.Error(), "unknown-baseline") {
		t.Fatalf("LoadBaseline returned %v, %v", bl, err)
	}
}

func TestValidateBaseline(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  string
		valid bool
	}{
		{" \t" + DefaultBaseline + "\n", DefaultBaseline, true},
		{" unknown-baseline ", "unknown-baseline", false},
		{" \t ", "", false},
	} {
		t.Run(tt.input, func(t *testing.T) {
			value := tt.input
			err := ValidateBaseline("baseline", &value)
			if (err == nil) != tt.valid || value != tt.want {
				t.Fatalf("ValidateBaseline yielded %q, %v, want %q, valid=%t", value, err, tt.want, tt.valid)
			}
		})
	}
}

func TestBaselineCheckValidRejectsInvalidEntries(t *testing.T) {
	for _, tt := range []struct {
		name string
		edit func(*Baseline)
		want string
	}{
		{"missing name", func(bl *Baseline) { bl.Name = "" }, "without name"},
		{"missing Ubuntu", func(bl *Baseline) { bl.Ubuntu = "" }, "no Ubuntu"},
		{"missing common packages", func(bl *Baseline) { bl.CommonPackages = nil }, "no common packages"},
		{"missing PostSRSd", func(bl *Baseline) { bl.PostSRSd = "" }, "no PostSRSd"},
		{"unknown PostSRSd", func(bl *Baseline) { bl.PostSRSd = "unknown" }, `release "unknown" of product "postsrsd"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bl, err := LoadBaseline(DefaultBaseline)
			if err != nil {
				t.Fatal(err)
			}
			tt.edit(bl)
			defer func() {
				if got := recover(); got == nil || !strings.Contains(fmt.Sprint(got), tt.want) {
					t.Errorf("checkValid panic = %v, want %q", got, tt.want)
				}
			}()
			bl.checkValid()
		})
	}
}

func TestBaselineShow(t *testing.T) {
	bl := Baseline{
		Name: DefaultBaseline, Ubuntu: "24.04 LTS", PostSRSd: "2.4.0",
		CommonPackages: []string{"curl"}, MailPackages: []string{"postfix"},
	}
	want := []string{
		"Baseline: " + DefaultBaseline + " (default)",
		"  Ubuntu:    24.04 LTS",
		"  PostSRSd:  2.4.0",
		"  Common Packages:",
		"    - curl",
		"  Mail Packages:",
		"    - postfix",
	}
	if got := bl.Show(); !slices.Equal(got, want) {
		t.Errorf("Show() = %q, want %q", got, want)
	}
	bl = Baseline{Name: "custom"}
	if got := bl.Show(); !slices.Equal(got, []string{"Baseline: custom"}) {
		t.Errorf("Show() for custom baseline = %q", got)
	}
}
