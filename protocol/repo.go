package protocol

import (
	"fmt"
)

type Repo struct {
	Name   string `json:"name"`
	Key    []byte `json:"key"`
	Source string `json:"source"`
	Prefs  string `json:"prefs"`
}

func (r Repo) String() string {
	return fmt.Sprintf("Name: %q, Key: %d Bytes, Source: %q", r.Name, len(r.Key), r.Source)
}
