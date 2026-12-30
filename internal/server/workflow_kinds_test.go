package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heimdeck/heimdeck/internal/auth"
	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/store"
)

func TestCompareWords(t *testing.T) {
	for _, c := range []struct {
		value, op, limit string
		want             bool
	}{
		{"offen", "=", "Offen", true}, {"offen", "!=", "zu", true}, {"Fenster offen", "has", "offen", true}, {"zu", "=", "offen", false},
		{"85 %", "=", "85", true}, {"85 %", "!=", "85 %", false}, {"3 offen", "=", "offen", false}, {"", "=", "an", false},
	} {
		if got, ok := compareValue(c.value, c.op, c.limit, i18n.DE); !ok || got != c.want {
			t.Errorf("%q %s %q = %v %v", c.value, c.op, c.limit, got, ok)
		}
	}
}

// Intervals, dates and the sun fire once, at their moment.
func TestMoments(t *testing.T) {
	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	at := func(s string) time.Time {
		x, _ := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
		return x
	}
	due := func(tr ruleTrigger, from, now string) bool {
		app.rules.since = at(from)
		_, _, ok := app.momentDue(0, tr, at(now), i18n.DE)
		return ok
	}
	every := ruleTrigger{Kind: "every", Every: 15}
	if !due(every, "2026-12-30 10:14:50", "2026-12-30 10:15:20") || due(every, "2026-12-30 10:15:20", "2026-12-30 10:15:50") {
		t.Error("every 15 minutes")
	}
	date := ruleTrigger{Kind: "date", Date: "2026-12-31", Time: "23:59"}
	if !due(date, "2026-12-31 23:58:50", "2026-12-31 23:59:20") || due(date, "2027-12-31 23:58:50", "2027-12-31 23:59:20") {
		t.Error("a date comes once")
	}
	date.Yearly = true
	if !due(date, "2027-12-31 23:58:50", "2027-12-31 23:59:20") {
		t.Error("a yearly date comes every year")
	}
	if due(ruleTrigger{Kind: "every"}, "2026-12-30 10:14:50", "2026-12-30 10:15:20") {
		t.Error("no interval, no moment")
	}
}

// Text values, changes, "or", flags, the result of a call, retries, the way
// out on failure, forecasts – and the API other programs use.
func TestWorkflowKinds(t *testing.T) {
	retryPause, untilTick = 10*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { retryPause, untilTick = 30*time.Second, 15*time.Second })
	var door atomic.Value
	door.Store("zu")
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"door": %q, "disk": "80 %%"}`, door.Load())
	}))
	defer svc.Close()
	var calls atomic.Int32
	var lastBody, lastAuth atomic.Value
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		lastBody.Store(string(b))
		lastAuth.Store(r.Header.Get("Authorization"))
		if r.URL.Path == "/flaky" && calls.Add(1) < 3 || r.URL.Path == "/broken" {
			w.WriteHeader(500)
			return
		}
		fmt.Fprint(w, `{"data": {"price": 12.5}}`)
	}))
	defer hook.Close()

	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	luis := newTestClient(t, srv.URL)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "de"})
	users, _ := st.Users()
	me := users[0].ID
	_, g := luis.call("POST", "/api/groups", map[string]any{"name": "Haus"})
	_, tile := luis.call("POST", "/api/tiles", map[string]any{"groupId": g["id"], "name": "Haus", "url": svc.URL, "integration": "customapi", "showWidget": true,
		"config": map[string]string{"stats": "Fenster = door\nPlatte = disk"}})
	id := int64(tile["id"].(float64))
	save := func(ru rule) (rule, string) {
		t.Helper()
		ru.On = true
		code, out := luis.call("POST", "/api/rules", ru)
		if code != 200 {
			return rule{}, fmt.Sprint(out["error"])
		}
		for _, x := range app.rulesOf(me) {
			if x.ID == out["id"] {
				return x, ""
			}
		}
		return rule{}, "gone"
	}
	must := func(ru rule) rule {
		t.Helper()
		x, problem := save(ru)
		if problem != "" {
			t.Fatalf("%s: %s", ru.Name, problem)
		}
		return x
	}
	run := func(r rule) ruleLogEntry { return app.runRule(context.Background(), me, r, "", runByHand) }
	note := []ruleAction{{Kind: "flag", Flag: "Gelaufen", Op: "+", Value: "1"}}
	flagIs := func(name, want string) {
		t.Helper()
		if got := app.flagsOf(me)[name].Value; got != want {
			t.Fatalf("flag %s = %q, want %q", name, got, want)
		}
	}
	look := func(r rule, at time.Time) (string, bool) {
		app.forget(id)
		return app.ruleDue(me, r, at)
	}
	now := time.Now()

	open := must(rule{Name: "Offen", Triggers: []ruleTrigger{{Kind: "value", Tile: id, Stat: "Fenster", Op: "=", Value: "offen"}}, Steps: note})
	change := must(rule{Name: "Anders", Cooldown: 5, Triggers: []ruleTrigger{{Kind: "value", Tile: id, Stat: "Fenster", Op: "change"}}, Steps: note})
	if _, fire := look(open, now); fire {
		t.Fatal("the window is closed")
	}
	if _, fire := look(change, now); fire {
		t.Fatal("nothing to compare with yet")
	}
	door.Store("offen")
	if why, fire := look(open, now); !fire || !strings.Contains(why, "Fenster: offen = offen") {
		t.Fatalf("open: %q %v", why, fire)
	}
	if why, fire := look(change, now); !fire || !strings.Contains(why, "zu → offen") {
		t.Fatalf("change: %q %v", why, fire)
	}
	// During the waiting time a change is kept.
	door.Store("gekippt")
	if _, fire := look(change, now.Add(time.Minute)); fire {
		t.Fatal("fired within the waiting time")
	}
	if why, fire := look(change, now.Add(6*time.Minute)); !fire || !strings.Contains(why, "offen → gekippt") {
		t.Fatalf("the change was lost: %q %v", why, fire)
	}
	if _, problem := save(rule{Name: "x", Triggers: []ruleTrigger{{Kind: "value", Tile: id, Stat: "Fenster", Op: ">", Value: "offen"}}, Steps: note}); problem == "" {
		t.Fatal("above a word was accepted")
	}

	// "Or", a time window, and flags as conditions.
	either := rule{AnyCond: true, Conds: []ruleCond{{Kind: "value", Tile: id, Stat: "Fenster", Op: "=", Value: "zu"}, {Kind: "time", From: "00:00", To: "00:00"}, {Kind: "value", Tile: flagsTile, Stat: "Urlaub", Op: "=", Value: "an"}}}
	if app.condsHold(me, "de", either) {
		t.Fatal("none of them holds")
	}
	if _, err := app.setFlag(me, "Urlaub", "=", "an"); err != nil {
		t.Fatal(err)
	}
	if !app.condsHold(me, "de", either) {
		t.Fatal("the flag holds")
	}
	either.AnyCond = false
	if app.condsHold(me, "de", either) {
		t.Fatal("not all of them hold")
	}

	// A call: header, the part of the answer, a retry; the result goes on.
	price := must(rule{Name: "Preis", Triggers: []ruleTrigger{{Kind: "manual"}}, Steps: []ruleAction{
		{Kind: "http", Method: "POST", URL: hook.URL + "/flaky", Text: `{"was": "{Merker · Urlaub}"}`, Headers: "Authorization: Bearer abc", Pick: "data.price", Retry: 3},
		{Kind: "if", If: &ruleCond{Kind: "result", Op: ">", Value: "10"}, Then: []ruleAction{{Kind: "flag", Flag: "Preis", Op: "=", Value: "{Ergebnis} ct"}}}}})
	e := run(price)
	if !e.OK || calls.Load() != 3 || lastBody.Load() != `{"was": "an"}` || lastAuth.Load() != "Bearer abc" {
		t.Fatalf("call: %+v, %d calls, %v", e, calls.Load(), lastBody.Load())
	}
	flagIs("Preis", "12.5 ct")
	if len(e.Steps) < 5 || e.Steps[0].At == 0 {
		t.Fatalf("steps in the log: %+v", e.Steps)
	}
	if _, problem := save(rule{Name: "x", Triggers: []ruleTrigger{{Kind: "manual"}}, Steps: []ruleAction{{Kind: "http", URL: hook.URL, Headers: "Host: other"}}}); problem == "" {
		t.Fatal("Host header accepted")
	}

	// When a step fails: another way, or the end.
	run(must(rule{Name: "Ersatz", Triggers: []ruleTrigger{{Kind: "manual"}}, Steps: []ruleAction{{Kind: "http", URL: hook.URL + "/broken"},
		{Kind: "if", If: &ruleCond{Kind: "failed"}, Then: []ruleAction{{Kind: "flag", Flag: "Weg", Op: "=", Value: "B"}}}}}))
	flagIs("Weg", "B")
	run(must(rule{Name: "Ende", Triggers: []ruleTrigger{{Kind: "manual"}}, Steps: []ruleAction{{Kind: "http", URL: hook.URL + "/broken", OnFail: "stop"}, {Kind: "flag", Flag: "Weg", Op: "=", Value: "C"}}}))
	flagIs("Weg", "B")

	// Wait until: it comes, or the time is over.
	app.setFlag(me, "Fertig", "=", "nein")
	wait := must(rule{Name: "Warten", Triggers: []ruleTrigger{{Kind: "manual"}}, Steps: []ruleAction{
		{Kind: "until", Minutes: 5, OnFail: "stop", If: &ruleCond{Kind: "value", Tile: flagsTile, Stat: "Fertig", Op: "=", Value: "ja"}}, {Kind: "flag", Flag: "Weg", Op: "=", Value: "gewartet"}}})
	done := make(chan ruleLogEntry)
	go func() { done <- run(wait) }()
	time.Sleep(60 * time.Millisecond)
	flagIs("Weg", "B")
	if rec := app.runRecords(me)[wait.ID]; !rec.Again || rec.Wake < now.Add(4*time.Minute).Unix() {
		t.Fatalf("record of the wait: %+v", rec)
	}
	app.setFlag(me, "Fertig", "=", "ja")
	<-done
	flagIs("Weg", "gewartet")
	// Continued after a restart when the time is over: it ends there.
	app.setFlag(me, "Fertig", "=", "nein")
	app.setFlag(me, "Weg", "=", "D")
	app.runRuleFrom(context.Background(), me, wait, "", runAuto, &runRecord{Rule: wait.ID, At: []int{0}, Wake: now.Add(-time.Minute).Unix(), Again: true, OK: true}, "")
	flagIs("Weg", "D")

	// A forecast: 1 % a day from 70 to 80 – 90 % in about ten days.
	var pts []store.Point
	for h := range 240 {
		pts = append(pts, store.Point{Name: recSeries + "Platte", T: now.Add(-time.Duration(240-h) * time.Hour).UnixMilli(), Value: 70 + float64(h)/24})
	}
	if err := st.AddPoints(id, pts); err != nil {
		t.Fatal(err)
	}
	full := ruleTrigger{Kind: "forecast", Tile: id, Stat: "Platte", Op: ">", Value: "90 %", Within: 14}
	if holds, why, ok := app.forecast(full, "80 %", now, "de"); !ok || !holds || !strings.Contains(why, "90 % in etwa 1") {
		t.Fatalf("forecast: %v %q %v", holds, why, ok)
	}
	full.Within = 5
	if holds, _, _ := app.forecast(full, "80 %", now, "de"); holds {
		t.Fatal("not within five days")
	}
	rise := ruleTrigger{Kind: "trend", Tile: id, Stat: "Platte", Op: ">", Value: "2", Within: 3 * 1440}
	if holds, why, ok := app.trend(rise, "80 %", now, "de"); !ok || !holds {
		t.Fatalf("trend: %q %v", why, ok)
	}
	rise.Value = "9"
	if holds, _, _ := app.trend(rise, "80 %", now, "de"); holds {
		t.Fatal("did not rise by nine")
	}
	must(rule{Name: "Voll", Triggers: []ruleTrigger{full}, Steps: note})
	if got := app.ruleRecords()[id]; len(got) != 1 || got[0] != "Platte" {
		t.Fatalf("recorded for the workflow: %v", got)
	}

	// Other programs.
	_, made := luis.call("POST", "/api/keys", map[string]any{"name": "HA", "scopes": []string{"run", "admin"}})
	key := made["key"].(string)
	api := func(method, path, key, body string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		res, err := luis.c.Do(req) // with the login cookie, which must not count
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if c, _ := api("GET", "/api/v1/tiles", "", ""); c != 401 {
		t.Fatalf("without a key: %d", c)
	}
	if c, _ := api("GET", "/api/v1/tiles", key, ""); c != 403 {
		t.Fatalf("without the right: %d", c)
	}
	if c, _ := api("GET", "/api/keys", key, ""); c != 200 { // by the cookie, as in the settings
		t.Fatal(c)
	}
	other := newTestClient(t, srv.URL)
	req, _ := http.NewRequest("GET", srv.URL+"/api/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+key)
	if res, _ := other.c.Do(req); res.StatusCode != 401 {
		t.Fatalf("a key opens the dashboard's own API: %d", res.StatusCode)
	}
	if c, b := api("PUT", "/api/v1/flags/Urlaub", key, "aus"); c != 200 {
		t.Fatalf("flag as text: %d %s", c, b)
	}
	flagIs("Urlaub", "aus")
	api("POST", "/api/v1/flags/Zahl?op=add", key, `{"value": 2.5}`)
	flagIs("Zahl", "2.5")
	called := must(rule{Name: "Ruf mich", Conds: []ruleCond{{Kind: "value", Tile: flagsTile, Stat: "Urlaub", Op: "=", Value: "an"}},
		Triggers: []ruleTrigger{{Kind: "call"}}, Steps: []ruleAction{{Kind: "flag", Flag: "Text", Op: "=", Value: "{Eintrag}"}}})
	if _, b := api("POST", "/api/v1/workflows/"+called.ID+"/run", key, `{"text": "hallo"}`); !strings.Contains(b, `"started":false`) {
		t.Fatalf("started against its condition: %s", b)
	}
	app.setFlag(me, "Urlaub", "=", "an")
	if c, b := api("POST", "/api/v1/workflows/ruf%20mich/run", key, `{"text": "hallo"}`); !strings.Contains(b, `"started":true`) {
		t.Fatalf("not started: %d %s", c, b)
	}
	for i := 0; i < 100 && app.flagsOf(me)["Text"].Value == ""; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	flagIs("Text", "hallo")
	for i := 0; i < 100 && len(app.runRecords(me)) > 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	api("POST", "/api/v1/workflows/"+called.ID+"/run", key, `{"title": "Kuma", "msg": "Radarr down"}`)
	for i := 0; i < 100 && app.flagsOf(me)["Text"].Value == "hallo"; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	flagIs("Text", "Radarr down")
	if c, _ := api("POST", "/api/v1/workflows/"+open.ID+"/run", key, ""); c != 403 {
		t.Fatalf("a workflow without that trigger: %d", c)
	}
	_, made = luis.call("POST", "/api/keys", map[string]any{"name": "Grafana", "scopes": []string{"read"}})
	reader := made["key"].(string)
	if c, b := api("GET", "/api/v1/metrics", reader, ""); c != 200 || !strings.Contains(b, `value="Platte"} 80`) {
		t.Fatalf("metrics: %d %s", c, b)
	}
	if c, b := api("GET", "/api/v1/tiles/haus", reader, ""); c != 200 || !strings.Contains(b, `"gekippt"`) || !strings.Contains(b, `"number":80`) {
		t.Fatalf("tile: %d %s", c, b)
	}
	if c, _ := api("PUT", "/api/v1/flags/Urlaub", reader, "x"); c != 403 {
		t.Fatalf("a reader sets a flag: %d", c)
	}
	entry := made["entry"].(map[string]any)
	luis.call("DELETE", fmt.Sprintf("/api/keys/%d", int64(entry["id"].(float64))), nil)
	if c, _ := api("GET", "/api/v1/tiles", reader, ""); c != 401 {
		t.Fatalf("a deleted key: %d", c)
	}
	users[0].Disabled = true
}

// A question with answers of its own in Telegram: the answer goes on as the result.
func TestWorkflowAsk(t *testing.T) {
	tg := newFakeTelegram(t)
	old := telegramAPI
	telegramAPI = tg.URL
	t.Cleanup(func() { telegramAPI = old })
	st := testStore(t)
	app := New(st, auth.New(st, false), nil, nil)
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go app.TelegramBots(ctx)
	luis := newTestClient(t, srv.URL)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "en"})
	luis.call("PUT", "/api/notify", map[string]string{"telegramToken": "123456:" + strings.Repeat("A", 35)})
	luis.call("PUT", "/api/settings", map[string]string{"telegramChat": "42"})
	users, _ := st.Users()
	me := users[0].ID
	ask := rule{Name: "Ask", On: true, Triggers: []ruleTrigger{{Kind: "manual"}}, Steps: []ruleAction{
		{Kind: "ask", Text: "Restart?", Options: []string{"Yes", "Later"}, Minutes: 5}, {Kind: "flag", Flag: "Said", Op: "=", Value: "{answer}"}}}
	if code, out := luis.call("POST", "/api/rules", ask); code != 200 {
		t.Fatalf("save: %v", out)
	}
	for i := 0; i < 200; i++ {
		if _, on := app.botChats(app.notifySecrets(me).TelegramToken); on {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	done := make(chan ruleLogEntry, 1)
	go func() { done <- app.runRule(ctx, me, app.rulesOf(me)[0], "", runByHand) }()
	q := tg.waitSent(t, "question", func(c tgSent) bool { return strings.Contains(fmt.Sprint(c.Body["text"]), "Restart?") })
	rows := q.Body["reply_markup"].(map[string]any)["inline_keyboard"].([]any)
	data := rows[1].([]any)[0].(map[string]any)["callback_data"].(string)
	tap := func(chat int64) {
		tg.push(map[string]any{"callback_query": map[string]any{"id": "1", "data": data, "from": map[string]any{"id": chat},
			"message": map[string]any{"message_id": 9, "chat": map[string]any{"id": chat, "type": "private"}}}})
	}
	tap(666) // a stranger
	time.Sleep(150 * time.Millisecond)
	select {
	case e := <-done:
		t.Fatalf("a stranger answered: %+v", e)
	default:
	}
	tap(42)
	select {
	case e := <-done:
		if !e.OK || app.flagsOf(me)["Said"].Value != "Later" {
			t.Fatalf("answer: %+v, flag %q", e, app.flagsOf(me)["Said"].Value)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("no answer arrived")
	}
}
