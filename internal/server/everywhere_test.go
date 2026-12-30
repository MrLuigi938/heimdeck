package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/heimdeck/heimdeck/internal/auth"
	"github.com/heimdeck/heimdeck/internal/store"
)

// The search covers all dashboards but no hidden group; messages of workflows
// reach the open page once; the AI reads what a tile recorded.
func TestEverywhere(t *testing.T) {
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"cpu": 42}`)
	}))
	defer svc.Close()
	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	luis := newTestClient(t, srv.URL)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "en"})
	users, _ := st.Users()
	me := users[0].ID
	_, second := luis.call("POST", "/api/boards", map[string]any{"name": "Cellar"})
	group := func(name string, board any, visibility string) int64 {
		_, g := luis.call("POST", "/api/groups", map[string]any{"name": name, "boardId": board, "visibility": visibility})
		return int64(g["id"].(float64))
	}
	tile := func(g int64, name string) int64 {
		_, x := luis.call("POST", "/api/tiles", map[string]any{"groupId": g, "name": name, "url": svc.URL, "integration": "lidarr", "showWidget": true, "secrets": map[string]string{"apiKey": "k"}})
		return int64(x["id"].(float64))
	}
	first := group("Media", nil, "")
	fg, _ := st.Group(first)
	tile(first, "Here")
	tile(group("Other", second["id"], ""), "There")
	hidden := group("Secret", nil, "")
	tile(hidden, "Hidden")
	if g, err := st.Group(hidden); err != nil {
		t.Fatal(err)
	} else {
		g.Visibility = store.Hidden
		if err := st.UpdateGroup(g); err != nil {
			t.Fatal(err)
		}
	}
	_, found := luis.call("GET", fmt.Sprintf("/api/search?q=dune&board=%d", fg.BoardID), nil)
	body, _ := found["_raw"].(string)
	if !strings.Contains(body, `"Here"`) || !strings.Contains(body, `"There"`) || !strings.Contains(body, `"board":"Cellar"`) || strings.Contains(body, "Hidden") {
		t.Fatalf("search: %s", body)
	}
	if strings.Index(body, `"Here"`) > strings.Index(body, `"There"`) {
		t.Fatalf("the open dashboard comes first: %s", body)
	}

	// Messages for the page: nothing old, each one once, delivered when a page listens.
	m := []notification{{Rule: true, Title: "Hot", Body: "90 %"}}
	if app.send(me, nil, m) {
		t.Fatal("delivered though no page listens")
	}
	_, r := luis.call("GET", "/api/notices", nil)
	if len(r["items"].([]any)) != 0 {
		t.Fatalf("old messages on the first look: %v", r)
	}
	if !app.send(me, nil, m) {
		t.Fatal("a page listens, but not delivered")
	}
	after := int64(r["last"].(float64))
	_, r = luis.call("GET", fmt.Sprintf("/api/notices?after=%d", after), nil)
	if len(r["items"].([]any)) != 1 {
		t.Fatalf("new message: %v", r)
	}
	_, r = luis.call("GET", fmt.Sprintf("/api/notices?after=%d", int64(r["last"].(float64))), nil)
	if len(r["items"].([]any)) != 0 {
		t.Fatalf("shown twice: %v", r)
	}
	if app.send(me, nil, []notification{{Rule: true, Title: "x", Only: []string{"ntfy"}}}) {
		t.Fatal("only ntfy, which is not set up")
	}

	// The history.
	id := tile(first, "NAS")
	x, _ := st.Tile(id)
	x.Hide = []string{recPrefix + "CPU"}
	if err := st.SaveTile(&x); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := range 5 {
		st.AddPoints(id, []store.Point{{Name: recSeries + "CPU", T: now.AddDate(0, 0, -i).Add(-time.Hour).UnixMilli(), Value: float64(10 * (i + 1))}})
	}
	x, _ = st.Tile(id)
	text := app.historyText(x, "en", 7, now)
	if !strings.Contains(text, "## CPU") || !strings.Contains(text, "average 10") || !strings.Contains(text, "average 50") {
		t.Fatalf("history: %s", text)
	}
	if w := app.weekValues([]store.Tile{x}, "en", now); !strings.Contains(w, "NAS · CPU: average 30 (lowest 10, highest 50)") {
		t.Fatalf("week: %s", w)
	}
}
