package protocol

import (
	"fmt"

	"github.com/gd-tools/gd-tools/render"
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

// AddRepRepo adds an Ubuntu package repo to the request.
func (req *Request) AddRepo(name string) {
	if req == nil {
		return
	}

	keyPath := fmt.Sprintf("apt/keys/%s.asc", name)
	key := render.Parse(keyPath, nil)

	srcPath := fmt.Sprintf("apt/sources.d/%s.sources", name)
	src := render.Parse(srcPath, nil)

	repo := Repo{
		Name:   name,
		Key:    key,
		Source: string(src),
	}

	prefs, err := render.TryLoad("apt/preferences.d/" + name)
	if err == nil {
		repo.Prefs = string(prefs)
	}

	req.Repos = append(req.Repos, repo)
}
