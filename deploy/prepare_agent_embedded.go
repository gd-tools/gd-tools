//go:build embedagent

package deploy

import _ "embed"

//go:embed artifacts/gd-tools-linux-amd64
var embeddedAgent []byte

func bootstrapAgentBinary() ([]byte, error) {
	return embeddedAgent, nil
}
