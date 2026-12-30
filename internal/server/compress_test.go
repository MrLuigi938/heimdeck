package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/heimdeck/heimdeck/internal/integrations"
	"github.com/heimdeck/heimdeck/internal/store"
)

func TestCompressJSON(t *testing.T) {
	long := strings.Repeat("Heimdeck ", 500)
	h := compressJSON(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/long":
			writeJSON(w, map[string]string{"a": long})
		case "/api/short":
			writeJSON(w, map[string]string{"a": "b"})
		case "/api/bad":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(404)
			io.WriteString(w, `{"error":"`+long+`"}`)
		case "/api/stream":
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, long)
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Errorf("flush: %v", err)
			}
		}
	}))
	for _, c := range []struct {
		path   string
		gz     bool
		status int
	}{{"/api/long", true, 200}, {"/api/short", false, 200}, {"/api/bad", true, 404}, {"/api/stream", false, 200}} {
		r := httptest.NewRequest("GET", c.path, nil)
		r.Header.Set("Accept-Encoding", "br, gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if got := rec.Header().Get("Content-Encoding") == "gzip"; got != c.gz || rec.Code != c.status {
			t.Errorf("%s: gzip %v, status %d", c.path, got, rec.Code)
			continue
		}
		if c.gz {
			zr, err := gzip.NewReader(rec.Body)
			if err != nil {
				t.Fatal(err)
			}
			if b, err := io.ReadAll(zr); err != nil || !strings.Contains(string(b), long) {
				t.Errorf("%s: broken body (%v)", c.path, err)
			}
		}
	}
}

func TestGzipAssets(t *testing.T) {
	g := &gzipAssets{files: fstest.MapFS{"assets/a.js": {Data: []byte(strings.Repeat("let a = 1;", 300))}, "b.jpg": {Data: []byte("x")}}}
	r := httptest.NewRequest("GET", "/assets/a.js", nil)
	rec := httptest.NewRecorder()
	if g.serve(rec, r, "assets/a.js") {
		t.Fatal("compressed for a browser that does not ask for it")
	}
	r.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	if !g.serve(rec, r, "assets/a.js") || rec.Header().Get("Content-Encoding") != "gzip" || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("not compressed: %v", rec.Header())
	}
	if g.serve(httptest.NewRecorder(), r, "b.jpg") {
		t.Fatal("pictures are compressed already")
	}
}

// Reports and workflows must not take what someone saw on the page last night.
func TestRecentData(t *testing.T) {
	s := New(testStore(t), nil, nil, nil)
	tile := store.Tile{ID: 7, Integration: "no-such-service"}
	old := &integrations.Widget{Stats: []integrations.Stat{{Label: "A", Value: "old"}}}
	s.widgets[widgetKey(7, "de")] = cached[*integrations.Widget]{at: time.Now().Add(-10 * time.Hour), val: old}
	if w, _, err := s.widgetRecent(tile, "de", time.Second); w == old || err == nil {
		t.Fatalf("a ten hours old value passed as current: %v %v", w, err)
	}
	s.widgets[widgetKey(7, "de")] = cached[*integrations.Widget]{at: time.Now().Add(-time.Minute), val: old}
	if w, pending, err := s.widgetRecent(tile, "de", time.Second); w != old || pending || err != nil {
		t.Fatal("a value of a minute ago is fine")
	}
}
