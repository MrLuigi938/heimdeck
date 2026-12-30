package server

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heimdeck/heimdeck/internal/auth"
)

// A slow service must not hold up the hits of the others: the fast one's line
// arrives while the slow one still has not answered.
func TestSearchComesServiceByService(t *testing.T) {
	release := make(chan struct{})
	service := func(wait bool) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if wait {
				select {
				case <-release:
				case <-r.Context().Done():
				}
			}
			fmt.Fprint(w, `[]`)
		}))
		t.Cleanup(s.Close)
		return s
	}
	st := testStore(t)
	srv := httptest.NewServer(New(st, auth.New(st, false), nil, nil).Handler())
	t.Cleanup(srv.Close)
	luis := newTestClient(t, srv.URL)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "en"})
	_, g := luis.call("POST", "/api/groups", map[string]any{"name": "Media"})
	for name, url := range map[string]string{"Fast": service(false).URL, "Slow": service(true).URL} {
		luis.call("POST", "/api/tiles", map[string]any{"groupId": g["id"], "name": name, "url": url, "integration": "lidarr", "secrets": map[string]string{"apiKey": "k"}})
	}
	resp, err := luis.c.Get(srv.URL + "/api/search?stream=1&q=dune")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	in := bufio.NewScanner(resp.Body)
	line := func() string { in.Scan(); return in.Text() }
	if l := line(); !strings.HasPrefix(l, `{"asked":[`) || !strings.Contains(l, ",") {
		t.Fatalf("first line: %s", l)
	}
	if l := line(); !strings.Contains(l, `"Fast"`) {
		t.Fatalf("second line: %s", l)
	}
	close(release)
	if l := line(); !strings.Contains(l, `"Slow"`) {
		t.Fatalf("third line: %s", l)
	}
	if in.Scan() {
		t.Fatalf("more: %s", in.Text())
	}
}
