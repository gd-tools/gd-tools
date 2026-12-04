package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestLanguage(t *testing.T) {
	tests := []struct {
		name, organization string
		headers            []string
		want               Language
	}{
		{"regional", "de", []string{"EN-GB"}, English},
		{"weighted", "de", []string{"de-DE;q=0.3,en-US;q=0.8"}, English},
		{"equal weights", "de", []string{"en;q=0.8", "de;q=0.8"}, English},
		{"unsupported first", "de", []string{"fr,en;q=0.2"}, English},
		{"zero weight", "en", []string{"en;q=0,de;q=0.1"}, German},
		{"invalid q and tag", "de", []string{"de;q=1.1,en--US,de;q=0.0001,en;q=0.2"}, English},
		{"wildcard selects organization", "en", []string{"fr,*;q=0.5"}, English},
		{"wildcard honors exclusion", "en", []string{"en;q=0,*;q=0.5"}, German},
		{"unsupported languages use organization", "en", []string{"fr,es;q=0.9"}, English},
		{"missing header uses organization", "en", nil, English},
		{"unknown organization defaults to German", "fr", nil, German},
		{"missing organization defaults to German", "", nil, German},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, header := range tt.headers {
				r.Header.Add("Accept-Language", header)
			}
			if got := RequestLanguage(r, tt.organization); got != tt.want {
				t.Fatalf("language = %q, want %q", got, tt.want)
			}
		})
	}
}
