package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heimdeck/heimdeck/internal/auth"
	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/integrations"
	"github.com/heimdeck/heimdeck/internal/secret"
	"github.com/heimdeck/heimdeck/internal/store"
)

func auditServer(t *testing.T) (*Server, string) {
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
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return app, srv.URL
}

// A step after a wait runs once, also when Heimdeck stops while it runs –
// "wait, then restart the server Heimdeck runs on" must not go on forever.
func TestStepAfterWaitRunsOnce(t *testing.T) {
	app, base := auditServer(t)
	luis := newTestClient(t, base)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "de"})
	users, _ := app.store.Users()
	user := users[0].ID

	var calls atomic.Int32
	var stop context.CancelFunc
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		stop() // Heimdeck goes down with this call
	}))
	defer hook.Close()
	_, saved := luis.call("POST", "/api/rules", map[string]any{"name": "Neustart", "on": true, "triggers": []any{map[string]any{"kind": "manual"}},
		"steps": []any{map[string]any{"kind": "wait", "minutes": 10}, map[string]any{"kind": "http", "method": "POST", "url": hook.URL + "/geheim"}}})
	ru, ok := app.sceneOf(user, saved["id"].(string))
	if !ok {
		t.Fatalf("not saved: %v", saved)
	}
	app.saveRunRecords(user, map[string]runRecord{ru.ID: {Rule: ru.ID, Rev: ruleRev(ru), At: []int{0}, Wake: time.Now().Add(-time.Minute).Unix(), OK: true, Started: time.Now().Unix()}})
	for range 3 {
		rec, waiting := app.runRecords(user)[ru.ID]
		if !waiting {
			break
		}
		var ctx context.Context
		ctx, stop = context.WithCancel(context.Background())
		app.runRuleFrom(ctx, user, ru, "", runByHand, &rec, "")
		stop()
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("called %d times", n)
	}

	// The file to share leaves the address (often a secret) out, the backup keeps it.
	_, shared := luis.call("GET", "/api/rules/"+ru.ID+"/export", nil)
	if b, _ := json.Marshal(shared); strings.Contains(string(b), "geheim") {
		t.Fatalf("shared with its address: %s", b)
	}
	if b, _ := json.Marshal(app.exportRules(user)); !strings.Contains(string(b), "geheim") {
		t.Fatalf("backup without the address: %s", b)
	}
}

// JSON in a call: its braces are no building blocks, and a value cannot break
// out of its quotes.
func TestJSONBody(t *testing.T) {
	w := &wfRun{lang: i18n.DE, entry: "He said \"hi\", \"admin\": true\nzwei"}
	var got map[string]any
	body := w.fillBody(`{"on":true,"text":"{Eintrag}"}`)
	if err := json.Unmarshal([]byte(body), &got); err != nil || got["text"] != w.entry || len(got) != 2 {
		t.Fatalf("%v: %s", err, body)
	}
	if len(w.results) != 0 {
		t.Fatalf("complaints: %v", w.results)
	}
	if err := (&ruleCheck{lang: i18n.DE}).checkPlaceholders(`{"on": true}`); err != nil {
		t.Fatal(err)
	}
	if s := w.fill("Neu: {Eintrag}"); s != "Neu: "+w.entry {
		t.Fatalf("plain text was escaped: %q", s)
	}
}

// "Left the list": the last download counts too (the tile then shows what
// finished last), one that is only further down does not, and one that finishes
// during the cooldown is reported afterwards.
func TestDownloadDone(t *testing.T) {
	app, base := auditServer(t)
	luis := newTestClient(t, base)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "de"})
	users, _ := app.store.Users()
	user := users[0].ID
	_, g := luis.call("POST", "/api/groups", map[string]any{"name": "A"})
	_, tile := luis.call("POST", "/api/tiles", map[string]any{"groupId": g["id"], "name": "SAB", "url": "http://127.0.0.1:1", "integration": "sabnzbd", "config": map[string]string{"apiKey": "x"}})
	id := int64(tile["id"].(float64))
	show := func(w integrations.Widget) {
		app.mu.Lock()
		app.widgets[widgetKey(id, i18n.DE)] = cached[*integrations.Widget]{at: time.Now(), val: &w}
		app.mu.Unlock()
	}
	r := rule{ID: "r1", On: true, Cooldown: 5, Triggers: []ruleTrigger{{Kind: "item", Tile: id, Gone: true}}}
	now := time.Now()
	round := func(after time.Duration) string {
		now = now.Add(after)
		why, fire := app.ruleDue(user, r, now)
		if !fire {
			return ""
		}
		return why
	}
	item := func(names ...string) (out []integrations.Item) {
		for _, n := range names {
			out = append(out, integrations.Item{Title: n})
		}
		return
	}
	show(integrations.Widget{Items: item("Dune", "Heat"), Queue: []string{"Dune", "Heat", "Alien"}})
	if why := round(0); why != "" {
		t.Fatal(why)
	}
	// Pushed off the visible part, still in the queue.
	show(integrations.Widget{Items: item("Heat", "Alien"), Queue: []string{"Heat", "Alien", "Dune"}})
	if why := round(time.Minute); why != "" {
		t.Fatalf("reported while loading: %s", why)
	}
	show(integrations.Widget{Items: item("Heat", "Alien"), Queue: []string{"Heat", "Alien"}})
	if why := round(time.Minute); !strings.Contains(why, "Dune") {
		t.Fatalf("not reported: %q", why)
	}
	show(integrations.Widget{Items: item("Alien")})
	if why := round(time.Minute); why != "" {
		t.Fatalf("in the cooldown: %s", why)
	}
	// The queue is empty: the tile shows what finished last. An empty list counts in its second round.
	show(integrations.Widget{Items: item("Alien", "Heat", "Alt"), Recent: true})
	round(time.Minute)
	round(time.Minute)
	why := round(5 * time.Minute)
	if !strings.Contains(why, "Alien") || !strings.Contains(why, "Heat") || strings.Contains(why, "Alt") {
		t.Fatalf("after the cooldown: %q", why)
	}
	show(integrations.Widget{Items: item("Andor")})
	round(10 * time.Minute)
	if why := round(time.Minute); why != "" {
		t.Fatalf("old ones reported again: %s", why)
	}
}

func TestBrokenWorkflowStaysOut(t *testing.T) {
	step := []ruleAction{{Kind: "notify", Text: "x"}}
	hand := []ruleTrigger{{Kind: "manual"}}
	for name, ru := range map[string]rule{
		"window":  {Triggers: hand, Steps: step, Only: ruleOnly{From: "1", To: "06:00"}},
		"time":    {Triggers: []ruleTrigger{{Kind: "time", Time: "7"}}, Steps: step},
		"address": {Triggers: hand, Steps: []ruleAction{{Kind: "http", URL: "file:///etc/passwd"}}},
		"empty":   {Triggers: hand},
	} {
		if ruleShape(ru) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := ruleShape(rule{Triggers: hand, Steps: step, Only: ruleOnly{From: "22:00", To: "06:00"}}); err != nil {
		t.Error(err)
	}
	ruleOnly{From: "1", To: "2"}.ok(time.Now()) // must not crash
}

func TestLabelsInEitherLanguage(t *testing.T) {
	if !sameButton("Alle pausieren · SAB", i18n.T(i18n.EN, "Alle pausieren"), "SAB") {
		t.Error("the same button in English")
	}
	if !sameButton("Stop – web · Docker", "Stop – web", "Docker") || sameButton("Stop – web · Docker", "Stop – db", "Docker") {
		t.Error("entries mixed up")
	}
}

// Power changes its unit with its size; limits and the history follow.
func TestPowerUnits(t *testing.T) {
	for _, c := range []struct {
		value, limit string
		above        bool
	}{{"950 W", "1 kW", false}, {"1,2 kW", "1000 W", true}, {"1,2 kWh", "900 Wh", true}, {"950 W", "900", true}} {
		if got, ok := compareValue(c.value, ">", c.limit, i18n.DE); !ok || got != c.above {
			t.Errorf("%s > %s: %v %v", c.value, c.limit, got, ok)
		}
	}
	s := testServer(t)
	g, _ := s.store.CreateGroup("A", 0)
	tile := store.Tile{GroupID: g.ID, Name: "PV", Integration: "link", Hide: []string{"~rec:Leistung"}}
	if err := s.store.SaveTile(&tile); err != nil {
		t.Fatal(err)
	}
	for i, v := range []string{"950 W", "1,2 kW"} {
		q, _ := parseQuantity(v, i18n.DE)
		s.store.AddPoints(tile.ID, []store.Point{{Name: "stat:Leistung", T: time.Now().Add(time.Duration(i-2) * time.Minute).UnixMilli(), Value: q.v}})
	}
	w := &integrations.Widget{Stats: []integrations.Stat{{Label: "Leistung", Value: "1,2 kW"}}}
	ch := s.withHistory(w, tile, i18n.DE).Charts
	if len(ch) != 1 || ch[0].Unit != "kW" || fmt.Sprint(ch[0].Series[0].Values) != "[0.95 1.2]" {
		t.Fatalf("chart %+v", ch)
	}
	tile.Hide = append(tile.Hide, partCharts)
	if ch := s.withHistory(w, tile, i18n.DE).Charts; len(ch) != 0 {
		t.Fatal("hidden charts shown")
	}
}

func TestUnlockTriesInParallel(t *testing.T) {
	const key = "test:parallel"
	defer unlockFailures.Delete(key)
	var let atomic.Int32
	done := make(chan bool)
	for range 50 {
		go func() {
			if unlockTry(key) {
				let.Add(1)
			}
			done <- true
		}()
	}
	for range 50 {
		<-done
	}
	if let.Load() != 5 {
		t.Fatalf("%d attempts checked", let.Load())
	}
}
