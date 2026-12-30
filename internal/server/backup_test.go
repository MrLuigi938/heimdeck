package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heimdeck/heimdeck/internal/auth"
	"github.com/heimdeck/heimdeck/internal/secret"
	"github.com/heimdeck/heimdeck/internal/store"
)

func testStore(t *testing.T) *store.Store {
	t.Helper()
	dir := t.TempDir()
	box, err := secret.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "test.db"), box)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func backupServer(t *testing.T) (*store.Store, *Server, *testClient) {
	t.Helper()
	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	c.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "en"})
	return st, app, c
}

// A backup brings the dashboards back as they were, although all their numbers
// are different on the other Heimdeck.
func TestBackupKeepsArrangement(t *testing.T) {
	st, app, luis := backupServer(t)
	users, _ := st.Users()
	me := users[0].ID
	// Some numbers are used up, so nothing matches by accident.
	for range 3 {
		b := store.Board{OwnerID: me, Name: "gone"}
		st.SaveBoard(&b)
		st.DeleteBoard(b.ID)
	}
	board := store.Board{OwnerID: me, Name: "Media", Icon: "sym:film"}
	empty := store.Board{OwnerID: me, Name: "Empty", Icon: "sym:haus", Theme: "nord"}
	st.SaveBoard(&board)
	st.SaveBoard(&empty)
	g, _ := st.CreateGroup("Films", board.ID)
	tile := store.Tile{GroupID: g.ID, Name: "Hook", Integration: "webhook", Config: map[string]string{"hookKey": "abcdefghijklmnopqrstuvwx"}, ShowWidget: true}
	if err := st.SaveTile(&tile); err != nil {
		t.Fatal(err)
	}
	layout := fmt.Sprintf(`{"boards":{"%d":{"mode":"free","desktop":{"g%d":{"x":2,"y":3,"w":4,"h":5},"i1a":{"x":0,"y":0,"w":2,"h":2}},"blocks":{"i1a":{"type":"chart","tile":%d,"opt":{"pictures":"album:%d:7:x"}}}}}}`, board.ID, g.ID, tile.ID, tile.ID)
	if code, body := luis.call("PUT", "/api/settings", map[string]string{"pageLayout": layout, "pageWidthBoards": fmt.Sprintf(`{"%d":"wide"}`, board.ID)}); code != 200 {
		t.Fatalf("settings: %d %v", code, body)
	}
	app.addMemory(me, "The bins go out on Thursday", "en")

	code, backup := luis.call("GET", "/api/export", nil)
	if raw, _ := json.Marshal(backup); code != 200 || strings.Contains(string(raw), "abcdefghijklmnopqrstuvwx") {
		t.Fatalf("export: %d, or a key in it", code)
	}

	st2, app2, other := backupServer(t)
	if code, res := other.call("POST", "/api/import", backup); code != 200 || res["tiles"] != float64(1) {
		t.Fatalf("import: %d %v", code, res)
	}
	users2, _ := st2.Users()
	byName := map[string]store.Board{}
	boards, _ := st2.BoardsOf(users2[0].ID)
	for _, b := range boards {
		byName[b.Name] = b
	}
	m := byName["Media"]
	if m.Icon != "sym:film" || byName["Empty"].Theme != "nord" {
		t.Fatalf("dashboards: %+v", boards)
	}
	tiles, _ := st2.Tiles()
	groups, _ := st2.Groups()
	var gid int64
	for _, x := range groups {
		if x.Name == "Films" {
			gid = x.ID
		}
	}
	got := app2.settingsFor(users2[0].ID)
	for _, want := range []string{fmt.Sprintf(`"%d":{`, m.ID), fmt.Sprintf(`"g%d":{`, gid), fmt.Sprintf(`"tile":%d`, tiles[0].ID), fmt.Sprintf(`album:%d:7:x`, tiles[0].ID)} {
		if !strings.Contains(got["pageLayout"], want) {
			t.Errorf("no %s in the layout %s", want, got["pageLayout"])
		}
	}
	if got["pageWidthBoards"] != fmt.Sprintf(`{"%d":"wide"}`, m.ID) {
		t.Errorf("widths: %s", got["pageWidthBoards"])
	}
	if mem := app2.memoryOf(users2[0].ID); len(mem) != 1 {
		t.Errorf("memory: %v", mem)
	}
	if k := tiles[0].Config["hookKey"]; len(k) < 16 {
		t.Errorf("no new address for the webhook: %q", k)
	}
}
