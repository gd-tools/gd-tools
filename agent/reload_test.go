package agent

import (
	"github.com/gd-tools/gd-tools/layout"
)

type serviceReturner struct {
	layout.NoopReturner
	output func(string, ...string) (string, error)
}

func (r serviceReturner) OutputRawDir(_ string, name string, args ...string) (string, error) {
	return r.output(name, args...)
}
