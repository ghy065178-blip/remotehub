package console

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbeddedPWAAssets(t *testing.T) {
	h := Handler()

	for _, tc := range []struct {
		path    string
		contain string
	}{
		{"/", "RemoteHub"},
		{"/manifest.webmanifest", "standalone"},
		{"/icon.svg", "<svg"},
		{"/app.js", "rustdesk://"},
		{"/style.css", "@media (max-width: 640px)"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.contain) {
			t.Fatalf("GET %s missing %q", tc.path, tc.contain)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	var manifest map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("invalid webmanifest JSON: %v", err)
	}
}
