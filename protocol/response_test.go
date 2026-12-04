package protocol

import (
	"errors"
	"slices"
	"testing"
)

func TestResponseJSON(t *testing.T) {
	resp := Response{Version: "test", AppReady: true, Breakpoint: "pending", UserID: UserID{Name: "vmail", UID: "1000", GID: "1001"}}
	resp.SetError(errors.New("failed"))
	resp.SetError(nil)
	resp.Info("one", []string{"two", "three"})
	resp.Infof("count %d", 4)
	resp.Infof("")
	resp.Services.Add("caddy")
	assertWireJSON(t, resp, &Response{}, `{"version":"test","error":"failed","breakpoint":"pending","app_ready":true,"info_lines":["one","two","three","count 4"],"services":["caddy"],"user_id":{"name":"vmail","uid":"1000","gid":"1001"}}`)
	if !slices.Equal(resp.InfoLines.Lines(), []string{"one", "two", "three", "count 4"}) || resp.String() == "" {
		t.Fatal("unexpected response information")
	}
	var missing *Response
	missing.Info("ignored")
	missing.Infof("ignored")
	missing.SetError(errors.New("ignored"))
	if missing.String() != "" {
		t.Error("nil response should have empty display")
	}
}
