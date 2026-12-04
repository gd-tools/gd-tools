package baseline

import (
	"fmt"
	"strings"

	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/render"
)

const (
	BaselinesTemplate = "system/baselines.json"
	DefaultBaseline   = "noble-001"
)

// Baseline describes the desired system baseline.
type Baseline struct {
	Name   string `json:"name"`   // e.g. "noble-001"
	Ubuntu string `json:"ubuntu"` // e.g. "24.04 LTS"

	// Fixed version of PostSRSd.
	PostSRSd string `json:"postsrsd"`

	CommonPackages []string `json:"common_packages"` // standard Ubuntu packages
	MailPackages   []string `json:"mail_packages"`   // additional packages for Mail server
}

// loadBaselines loads and validates the embedded baselines.
func LoadAllBaselines() []Baseline {
	var baselines []Baseline

	render.JSON(BaselinesTemplate, nil, &baselines)
	seen := make(map[string]struct{}, len(baselines))

	for i := range baselines {
		baselines[i].checkValid()
		if _, ok := seen[baselines[i].Name]; ok {
			panic(fmt.Errorf("found duplicate baseline %q", baselines[i].Name))
		}
		seen[baselines[i].Name] = struct{}{}
	}

	return baselines
}

// LoadBaseline returns a baseline by name.
func LoadBaseline(name string) (*Baseline, error) {
	baselines := LoadAllBaselines()

	for i := range baselines {
		if baselines[i].Name == name {
			return &baselines[i], nil
		}
	}

	return nil, fmt.Errorf("baseline %q not found", name)
}

func ValidateBaseline(name string, baselinePtr *string) error {
	if baselinePtr == nil {
		panic("missing baselinePtr in ValidateBaseline()")
	}

	*baselinePtr = strings.TrimSpace(*baselinePtr)

	if _, err := LoadBaseline(*baselinePtr); err != nil {
		return err
	}

	return nil
}

// Check baseline, just some basic checks.
func (bl *Baseline) checkValid() {
	if bl.Name == "" {
		panic("found baseline without name")
	}
	if bl.Ubuntu == "" {
		panic(fmt.Errorf("baseline %q has no Ubuntu", bl.Name))
	}

	if len(bl.CommonPackages) == 0 {
		panic(fmt.Errorf("baseline %q has no common packages", bl.Name))
	}

	if bl.PostSRSd == "" {
		panic(fmt.Errorf("baseline %q has no PostSRSd", bl.Name))
	}
	if _, _, err := FindRelease("postsrsd", bl.PostSRSd); err != nil {
		panic(err)
	}
}

// Info returns formatted information for the baseline.
func (bl *Baseline) Show() []string {
	if bl == nil {
		panic("missing baseline in Show()")
	}

	var bld protocol.Builder

	if bl.Name == DefaultBaseline {
		bld.Addf("Baseline: %s (default)", bl.Name)
	} else {
		bld.Addf("Baseline: %s", bl.Name)
	}

	if bl.Ubuntu != "" {
		bld.Addf("  Ubuntu:    %s", bl.Ubuntu)
	}
	if bl.PostSRSd != "" {
		bld.Addf("  PostSRSd:  %s", bl.PostSRSd)
	}

	if len(bl.CommonPackages) > 0 {
		bld.Add("  Common Packages:")
		for _, name := range bl.CommonPackages {
			bld.Addf("    - %s", name)
		}
	}

	if len(bl.MailPackages) > 0 {
		bld.Add("  Mail Packages:")
		for _, name := range bl.MailPackages {
			bld.Addf("    - %s", name)
		}
	}

	return bld.Lines()
}
