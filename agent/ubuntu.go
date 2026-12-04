package agent

import (
	"encoding/json"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
)

type proStatusJSON struct {
	Attached *bool `json:"attached"`
}

func SetUbuntuPro(lyt *layout.Layout, token string) (string, bool, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	attached := false

	current, err := lyt.OutputCommand("pro", "status", "--format", "json")
	if err != nil {
		return "", false, err
	}
	result := strings.Join(current, "\n")

	var st proStatusJSON
	if err := json.Unmarshal([]byte(result), &st); err != nil {
		return "", false, err
	}
	if st.Attached != nil && *st.Attached {
		attached = true
	}

	if token == "" {
		if attached {
			if err := lyt.RunCommand("pro", "detach", "--assume-yes"); err != nil {
				return "", false, err
			}
			return "[do] Ubuntu Pro has been detached", true, nil
		}
		return "[ok] Ubuntu Pro is not attached", false, nil
	}

	if attached {
		return "[ok] Ubuntu Pro is already attached", false, nil
	}

	if err := lyt.RunCommand("pro", "attach", token); err != nil {
		return "", false, err
	}

	return "[do] Ubuntu Pro has been attached", true, nil
}
