package protocol

import "testing"

func TestRepoJSONAndSummary(t *testing.T) {
	repo := Repo{Name: "caddy", Key: []byte("key"), Source: "deb example", Prefs: "preferences"}
	assertWireJSON(t, repo, &Repo{}, `{"name":"caddy","key":"a2V5","source":"deb example","prefs":"preferences"}`)
	if got, want := repo.String(), `Name: "caddy", Key: 3 Bytes, Source: "deb example"`; got != want {
		t.Errorf("repository summary = %q, want %q", got, want)
	}
}
