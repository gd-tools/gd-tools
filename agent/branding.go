package agent

import (
	"bytes"
	"net/http"
	"time"

	"github.com/gd-tools/gd-tools/layout"
)

func servePNG(lyt *layout.Layout, path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := lyt.ReadFile(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		http.ServeContent(w, r, "favicon.png", time.Time{}, bytes.NewReader(data))
	}
}
