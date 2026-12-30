package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/heimdeck/heimdeck/internal/auth"
)

// A workflow can be changed while its service does not answer – that is when
// one wants to – but not pointed at something that was never there.
func TestWorkflowEditWhileDown(t *testing.T) {
	var down atomic.Bool
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(500)
			return
		}
		fmt.Fprint(w, `{"cpu": 10, "queue": [{"name": "Dune"}]}`)
	}))
	defer svc.Close()
	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	luis := newTestClient(t, srv.URL)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "en"})
	_, g := luis.call("POST", "/api/groups", map[string]any{"name": "Server"})
	_, tile := luis.call("POST", "/api/tiles", map[string]any{"groupId": g["id"], "name": "NAS", "url": svc.URL, "integration": "customapi", "showWidget": true,
		"config": map[string]string{"stats": "CPU = cpu", "list": "queue", "item": "title = name", "buttons": "Pause = POST /pause"}})
	id := int64(tile["id"].(float64))
	users, _ := st.Users()
	acts := app.ruleTiles(app.botRequest(t.Context(), users[0].ID, "en"))[0].Actions
	if len(acts) != 1 {
		t.Fatalf("buttons: %+v", acts)
	}
	ru := rule{Name: "Hot", On: true, Triggers: []ruleTrigger{{Kind: "value", Tile: id, Stat: "CPU", Op: ">", Value: "90"}, {Kind: "item", Tile: id}},
		Steps: []ruleAction{{Kind: "button", Tile: id, Action: acts[0].ID, Params: acts[0].Params}, {Kind: "notify", Text: "old {NAS · CPU}"}}}
	code, saved := luis.call("POST", "/api/rules", ru)
	if code != 200 {
		t.Fatalf("save: %d %v", code, saved)
	}
	down.Store(true)
	app.forget(id)
	path := "/api/rules/" + saved["id"].(string)
	ru.Steps[1].Text = "new {NAS · CPU}"
	if code, body := luis.call("PUT", path, ru); code != 200 {
		t.Fatalf("change while down: %d %v", code, body)
	}
	kept := app.rulesOf(users[0].ID)[0]
	if kept.Steps[1].Text != "new {NAS · CPU}" || kept.Steps[0].Label != "Pause · NAS" || kept.Steps[0].Action != acts[0].ID {
		t.Fatalf("after the change: %+v", kept.Steps)
	}
	ru.Steps[0].Action = "invented"
	if code, _ := luis.call("PUT", path, ru); code != 400 {
		t.Fatalf("a button that never was: %d", code)
	}
}
