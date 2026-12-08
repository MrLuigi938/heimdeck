package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// The extension comes as a zip with its manifest at the top, named Heimdeck.
func TestChromeExtensionZip(t *testing.T) {
	rec := httptest.NewRecorder()
	handleChromeExtension(rec, httptest.NewRequest("GET", "/api/extension/chrome.zip", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("status %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	z, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]*zip.File{}
	for _, f := range z.File {
		names[f.Name] = f
	}
	for _, want := range []string{"manifest.json", "newtab.js", "options.html", "background.js", "icons/icon128.png", "_locales/de/messages.json", "_locales/en/messages.json"} {
		if names[want] == nil {
			t.Errorf("missing %s", want)
		}
	}
	rc, err := names["manifest.json"].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	var m struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Author  string `json:"author"`
	}
	if err := json.NewDecoder(rc).Decode(&m); err != nil || m.Name != "Heimdeck" || m.Version == "" || m.Author == "" {
		t.Fatalf("manifest %+v %v", m, err)
	}
}
