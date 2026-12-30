package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heimdeck/heimdeck/internal/auth"
	"github.com/heimdeck/heimdeck/internal/store"
)

// A shared dashboard brings the owner's arrangement, but nothing of what the
// owner keeps from that person – in no answer of the server.
func TestSharedLayout(t *testing.T) {
	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	luis := newTestClient(t, srv.URL)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "en"})
	luis.call("POST", "/api/users", map[string]string{"username": "anna", "password": "anna-pw-12345", "role": "user"})
	users, _ := st.Users()
	var me, annaID int64
	for _, u := range users {
		if u.Username == "anna" {
			annaID = u.ID
		} else {
			me = u.ID
		}
	}
	if annaID == 0 {
		t.Fatal("no second account")
	}
	anna := newTestClient(t, srv.URL)
	anna.call("POST", "/api/login", map[string]string{"username": "anna", "password": "anna-pw-12345"})

	board := store.Board{OwnerID: me, Name: "Home"}
	private := store.Board{OwnerID: me, Name: "Private"}
	st.SaveBoard(&board)
	st.SaveBoard(&private)
	tile := func(b int64, group, name string) (int64, int64) {
		g, _ := st.CreateGroup(group, b)
		x := store.Tile{GroupID: g.ID, Name: name, Integration: "link", URL: "http://192.0.2.1", Monitor: true}
		if err := st.SaveTile(&x); err != nil {
			t.Fatal(err)
		}
		return g.ID, x.ID
	}
	open, openTile := tile(board.ID, "Open", "Open tile")
	secret, secretTile := tile(board.ID, "Secret group", "Secret tile")
	_, otherTile := tile(private.ID, "Elsewhere", "Other tile")
	layout := fmt.Sprintf(`{"all":{"mode":"free","hidden":["boards","tools","greet"],"desktop":{"g%d":{"x":1,"y":2,"w":3,"h":4},"g%d":{"x":0,"y":9,"w":3,"h":4},"i1a":{"x":0,"y":0,"w":2,"h":2},"i2b":{"x":2,"y":0,"w":2,"h":2}},"blocks":{`+
		`"i1a":{"type":"text","opt":{"text":"Hello Anna"}},"i2b":{"type":"text","opt":{"text":"Gift ideas"}},"i3c":{"type":"chart","tile":%d},"i4d":{"type":"chart","tile":%d},"i5e":{"type":"chart","tile":%d},`+
		`"i6f":{"type":"photo","opt":{"pictures":"album:%d:1:Beach\nalbum:%d:2:Diary"}}}}}`, open, secret, openTile, secretTile, otherTile, openTile, otherTile)
	if code, body := luis.call("PUT", "/api/settings", map[string]string{"pageLayout": layout}); code != 200 {
		t.Fatalf("layout: %d %v", code, body)
	}
	share := fmt.Sprintf("/api/boards/%d/shares/%d", board.ID, annaID)
	if code, _ := luis.call("PUT", share, map[string]any{"actions": false, "hidden": []string{"../x"}}); code != 400 {
		t.Fatalf("nonsense accepted: %d", code)
	}
	if code, body := luis.call("PUT", share, map[string]any{"actions": false, "hidden": []string{fmt.Sprintf("g%d", secret), "i2b"}}); code != 200 {
		t.Fatalf("share: %d %v", code, body)
	}
	// Changing the buttons alone keeps what is hidden.
	luis.call("PUT", share, map[string]any{"actions": true})
	anna.call("POST", fmt.Sprintf("/api/boards/%d/accept", board.ID), nil)

	_, dash := anna.call("GET", "/api/dashboard", nil)
	raw, _ := json.Marshal(dash)
	for _, want := range []string{"Hello Anna", "Beach", `"i3c"`, fmt.Sprintf(`"g%d":{`, open), "Open tile", "greet"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("anna misses %s", want)
		}
	}
	for _, never := range []string{"Gift ideas", "Secret group", "Secret tile", `"i2b"`, `"i4d"`, `"i5e"`, "Diary", fmt.Sprintf(`"g%d"`, secret), `"tools"`} {
		if strings.Contains(string(raw), never) {
			t.Errorf("anna gets %s", never)
		}
	}
	if code, _ := anna.call("GET", fmt.Sprintf("/api/tiles/%d/widget", secretTile), nil); code != 404 {
		t.Errorf("hidden tile: %d", code)
	}
	for _, path := range []string{"/api/shares", "/api/uptime?range=24h", "/api/status", "/api/search?q=secret"} {
		_, b := anna.call("GET", path, nil)
		x, _ := json.Marshal(b)
		if strings.Contains(string(x), "Secret") || strings.Contains(string(x), `"hidden"`) || strings.Contains(string(x), fmt.Sprintf(`"%d":{`, secretTile)) || strings.Contains(string(x), fmt.Sprintf(`"tileId":%d,`, secretTile)) {
			t.Errorf("%s tells anna about it: %s", path, x)
		}
	}
	text, _ := app.dashboardContext(app.botRequest(t.Context(), annaID, "en"))
	if !strings.Contains(text, "Hello Anna") || strings.Contains(text, "Gift") || strings.Contains(text, "Secret") {
		t.Errorf("anna's AI: %s", text)
	}
	// The owner still has everything.
	_, mine := luis.call("GET", "/api/dashboard", nil)
	if x, _ := json.Marshal(mine); !strings.Contains(string(x), "Gift ideas") || !strings.Contains(string(x), "Secret tile") {
		t.Error("the owner lost something")
	}
}
