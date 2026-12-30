package server

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/heimdeck/heimdeck/internal/auth"
	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/store"
)

// The API for other programs (/api/v1): Home Assistant, Node-RED, n8n, a
// script or a phone shortcut read what the dashboard shows, start workflows,
// set flags and send messages. They sign in with a key of their own, made in
// the settings, which may do only what was ticked there. A key acts for the
// person who made it and sees what their workflows see: no locked or hidden
// groups, no hidden values. Buttons cannot be pressed directly – only by a
// workflow the person built for it.

const (
	scopeRead   = "read"   // tiles, values, flags, workflows
	scopeRun    = "run"    // start workflows, set flags
	scopeNotify = "notify" // send messages over the person's channels
	apiKeyStart = "hdk_"
	maxAPIBody  = 64 << 10
)

var apiScopes = []string{scopeRead, scopeRun, scopeNotify}

func newAPIKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return apiKeyStart + base64.RawURLEncoding.EncodeToString(b)
}

// withKey lets a request with a valid key of that scope through, as its
// person. Cookies do not count here, so no website can use the API through a
// logged-in browser.
func (s *Server) withKey(scope string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			key = r.Header.Get("X-API-Key")
		}
		var k store.APIKey
		var u store.User
		err := errNotFound
		if key = strings.TrimSpace(key); strings.HasPrefix(key, apiKeyStart) {
			if k, err = s.store.UseAPIKey(key); err == nil {
				u, err = s.store.User(k.UserID)
			}
		}
		if err != nil || u.Disabled {
			w.Header().Set("WWW-Authenticate", `Bearer realm="Heimdeck"`)
			writeErr(w, http.StatusUnauthorized, errors.New("Der Zugangsschlüssel fehlt oder gilt nicht"))
			return
		}
		if !slices.Contains(k.Scopes, scope) {
			writeErr(w, http.StatusForbidden, errors.New("Dieser Zugangsschlüssel darf das nicht"))
			return
		}
		if scope == scopeRun && !s.mayAutomate(u.ID) {
			writeErr(w, http.StatusForbidden, errAutomationsAdmins)
			return
		}
		lang := s.userLang(u.ID)
		w.Header().Set("Cache-Control", "no-store")
		ctx := context.WithValue(auth.NewContext(r.Context(), u.ID), langKey{}, lang)
		h(&langWriter{ResponseWriter: w, lang: lang}, r.WithContext(ctx))
	}
}

func (s *Server) connectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/tiles", s.withKey(scopeRead, s.apiTiles))
	mux.HandleFunc("GET /api/v1/tiles/{id}", s.withKey(scopeRead, s.apiTile))
	mux.HandleFunc("GET /api/v1/metrics", s.withKey(scopeRead, s.apiMetrics))
	mux.HandleFunc("GET /api/v1/flags", s.withKey(scopeRead, s.apiFlags))
	mux.HandleFunc("GET /api/v1/flags/{name}", s.withKey(scopeRead, s.apiFlag))
	mux.HandleFunc("PUT /api/v1/flags/{name}", s.withKey(scopeRun, s.apiSetFlag))
	mux.HandleFunc("POST /api/v1/flags/{name}", s.withKey(scopeRun, s.apiSetFlag))
	mux.HandleFunc("GET /api/v1/workflows", s.withKey(scopeRead, s.apiWorkflows))
	mux.HandleFunc("POST /api/v1/workflows/{id}/run", s.withKey(scopeRun, s.apiRun))
	mux.HandleFunc("POST /api/v1/notify", s.withKey(scopeNotify, s.apiNotify))
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, 404, errors.New("Diese Adresse gibt es in der Schnittstelle nicht"))
	})
}

// apiInput reads what a program sent: JSON, or plain text as {"text": …} –
// many devices can only send that. ?text= works too.
func apiInput(r *http.Request, v any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, maxAPIBody+1))
	if err != nil || len(b) > maxAPIBody {
		return errors.New("Der Inhalt ist zu lang")
	}
	text := strings.TrimSpace(string(b))
	if text == "" {
		text = r.URL.Query().Get("text")
	}
	if strings.HasPrefix(text, "{") {
		if json.Unmarshal([]byte(text), v) != nil {
			return errors.New("ungültige Anfrage")
		}
		return nil
	}
	j, _ := json.Marshal(map[string]string{"text": text, "value": text})
	return json.Unmarshal(j, v)
}

// apiText is what a program has to say; "message" and "msg" are what Grafana,
// Uptime Kuma and others call it.
type apiText struct {
	Text    string `json:"text"`
	Message string `json:"message"`
	Msg     string `json:"msg"`
}

func (t apiText) said() string {
	return strings.TrimSpace(firstNonEmptyStr(t.Text, t.Message, t.Msg))
}

type apiValue struct {
	Label  string   `json:"label"`
	Value  string   `json:"value"`            // as the tile shows it
	Number *float64 `json:"number,omitempty"` // the same as a number; sizes in bytes, power in W, energy in Wh
}

type apiTileDTO struct {
	ID     int64      `json:"id"`
	Name   string     `json:"name"`
	Group  string     `json:"group"`
	Kind   string     `json:"service"`
	Online *bool      `json:"online,omitempty"`
	Public *bool      `json:"publicOnline,omitempty"`
	Values []apiValue `json:"values"`
	Items  []apiItem  `json:"items,omitempty"`
}

type apiItem struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Badge    string `json:"badge,omitempty"`
}

func (s *Server) apiTileList(r *http.Request) []apiTileDTO {
	lang := langOf(r)
	out := []apiTileDTO{}
	for _, t := range s.ruleTiles(r) {
		if t.ID == flagsTile {
			continue
		}
		d := apiTileDTO{ID: t.ID, Name: t.Name, Group: t.Group, Kind: t.Kind, Values: []apiValue{}}
		s.mu.Lock()
		st, checked := s.latest[t.ID]
		s.mu.Unlock()
		if checked {
			d.Online = &st.Online
			if st.Ext != nil {
				d.Public = &st.Ext.Online
			}
		}
		for _, v := range t.Stats {
			if t.Down {
				break // only known from the workflows, no values
			}
			a := apiValue{Label: v.Label, Value: v.Value}
			if q, ok := parseQuantity(v.Value, lang); ok && numericRe.MatchString(v.Value) {
				a.Number = &q.v
			}
			d.Values = append(d.Values, a)
		}
		out = append(out, d)
	}
	return out
}

func (s *Server) apiTiles(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"tiles": s.apiTileList(r)})
}

func (s *Server) apiTile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, d := range s.apiTileList(r) {
		if strconv.FormatInt(d.ID, 10) != id && !strings.EqualFold(d.Name, id) {
			continue
		}
		if t, ok := s.readableTile(uid(r), d.ID); ok && t.ShowWidget {
			if wd, pending, err := s.widgetRecent(t, langOf(r), 6*time.Second); err == nil && !pending && wd != nil {
				for i, it := range hideParts(wd, t.Hide, langOf(r)).Items {
					if i == 50 {
						break
					}
					d.Items = append(d.Items, apiItem{it.Title, it.Subtitle, it.Badge})
				}
			}
		}
		writeJSON(w, d)
		return
	}
	writeErr(w, 404, errNotFound)
}

// apiMetrics writes the numbers in the text format of Prometheus.
func (s *Server) apiMetrics(w http.ResponseWriter, r *http.Request) {
	esc := strings.NewReplacer("\\", `\\`, "\"", `\"`, "\n", " ")
	var up, public, values strings.Builder
	for _, t := range s.apiTileList(r) {
		tile := fmt.Sprintf(`tile="%s",id="%d",service="%s"`, esc.Replace(t.Name), t.ID, esc.Replace(t.Kind))
		num := map[bool]int{true: 1}
		if t.Online != nil {
			fmt.Fprintf(&up, "heimdeck_up{%s} %d\n", tile, num[*t.Online])
		}
		if t.Public != nil {
			fmt.Fprintf(&public, "heimdeck_public_up{%s} %d\n", tile, num[*t.Public])
		}
		seen := map[string]bool{}
		for _, v := range t.Values {
			if v.Number != nil && !seen[v.Label] {
				seen[v.Label] = true
				fmt.Fprintf(&values, "heimdeck_value{%s,value=\"%s\"} %s\n", tile, esc.Replace(v.Label), strconv.FormatFloat(*v.Number, 'g', -1, 64))
			}
		}
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	io.WriteString(w, "# HELP heimdeck_up Whether the service answers.\n# TYPE heimdeck_up gauge\n"+up.String()+
		"# HELP heimdeck_public_up Whether the public address answers.\n# TYPE heimdeck_public_up gauge\n"+public.String()+
		"# HELP heimdeck_value A value shown on a tile (sizes in bytes, power in W, energy in Wh).\n# TYPE heimdeck_value gauge\n"+values.String())
}

func (s *Server) apiFlags(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"flags": s.flagList(uid(r))})
}

func (s *Server) apiFlag(w http.ResponseWriter, r *http.Request) {
	for _, f := range s.flagList(uid(r)) {
		if strings.EqualFold(f.Name, r.PathValue("name")) {
			writeJSON(w, f)
			return
		}
	}
	writeErr(w, 404, errNotFound)
}

func (s *Server) apiSetFlag(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Value any `json:"value"` // a number or true counts as its text
	}
	if err := apiInput(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	value := ""
	switch v := in.Value.(type) {
	case nil:
	case string:
		value = strings.TrimSpace(v)
	case float64:
		value = strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		value = strconv.FormatBool(v)
	default:
		writeErr(w, 400, errors.New("Der Wert muss ein Text, eine Zahl oder true/false sein"))
		return
	}
	op := "="
	if o := r.URL.Query().Get("op"); o == "add" {
		op = "+"
	} else if o != "" && o != "set" {
		writeErr(w, 400, errors.New("ungültige Anfrage"))
		return
	}
	now, err := s.setFlag(uid(r), r.PathValue("name"), op, value)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	writeJSON(w, map[string]string{"name": r.PathValue("name"), "value": now})
}

// calledFrom says whether other programs may start the workflow: it has the
// trigger for it, or it is a scene.
func (r rule) calledFrom() bool {
	return slices.ContainsFunc(r.Triggers, func(t ruleTrigger) bool { return t.Kind == "call" || t.Kind == "manual" })
}

func (s *Server) apiWorkflows(w http.ResponseWriter, r *http.Request) {
	type wf struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		On       bool   `json:"on"`
		Callable bool   `json:"callable"`
		Running  bool   `json:"running"`
		LastRun  int64  `json:"lastRun,omitempty"`
		LastOK   *bool  `json:"lastOk,omitempty"`
	}
	user := uid(r)
	out := []wf{}
	log := s.ruleLog(user)
	for _, ru := range s.rulesOf(user) {
		x := wf{ID: ru.ID, Name: ru.Name, On: ru.On, Callable: ru.On && ru.calledFrom()}
		s.rules.mu.Lock()
		_, x.Running = s.rules.running[stateKey(user, ru.ID)]
		s.rules.mu.Unlock()
		for i := range log {
			if log[i].Rule == ru.ID {
				x.LastRun, x.LastOK = log[i].At, &log[i].OK
				break
			}
		}
		out = append(out, x)
	}
	writeJSON(w, map[string]any{"workflows": out})
}

// apiRun starts a workflow for another program. Its time window and
// conditions count as for every trigger, and a button that asks asks in
// Telegram: no person confirmed anything here.
func (s *Server) apiRun(w http.ResponseWriter, r *http.Request) {
	var in apiText
	if err := apiInput(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	user, lang, id := uid(r), langOf(r), r.PathValue("id")
	rules := s.rulesOf(user)
	i := slices.IndexFunc(rules, func(x rule) bool { return x.ID == id })
	if i < 0 {
		i = slices.IndexFunc(rules, func(x rule) bool { return strings.EqualFold(x.Name, id) })
	}
	if i < 0 {
		writeErr(w, 404, errors.New("Diesen Workflow gibt es nicht"))
		return
	}
	ru := rules[i]
	if !ru.calledFrom() {
		writeErr(w, 403, errors.New("Dieser Workflow lässt sich nicht von außen starten – gib ihm den Auslöser „ein anderes Programm ruft“"))
		return
	}
	skip := func(reason string) {
		writeJSON(w, map[string]any{"started": false, "workflow": ru.Name, "reason": i18n.T(lang, reason)})
	}
	key := stateKey(user, ru.ID)
	s.rules.mu.Lock()
	_, busy := s.rules.running[key]
	s.rules.mu.Unlock()
	switch {
	case !ru.On:
		skip("Der Workflow ist ausgeschaltet")
		return
	case busy:
		skip("Der Workflow läuft schon")
		return
	case !ru.Only.ok(time.Now()):
		skip("Außerhalb seines Zeitfensters")
		return
	case !s.condsHold(user, lang, ru):
		skip("Seine Bedingungen gelten gerade nicht")
		return
	}
	text := clipText(in.said(), 1000)
	why := "🔌 " + i18n.T(lang, "Aufgerufen von außen")
	if text != "" {
		why += ": " + clip(text, 200)
	}
	slog.Info("Workflow von außen gestartet", "regel", ru.Name, "benutzer", s.usernameOf(user))
	go s.runRuleFrom(context.WithoutCancel(r.Context()), user, ru, why, runAuto, nil, text)
	writeJSON(w, map[string]any{"started": true, "workflow": ru.Name})
}

func (s *Server) apiNotify(w http.ResponseWriter, r *http.Request) {
	var in struct {
		apiText
		Title    string   `json:"title"`
		Channels []string `json:"channels"`
	}
	if err := apiInput(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	title, text := clip(strings.TrimSpace(in.Title), 100), clipText(in.said(), 2000)
	if text == "" {
		writeErr(w, 400, errors.New("Bitte einen Text für die Nachricht angeben"))
		return
	}
	for _, c := range in.Channels {
		if !slices.Contains([]string{"telegram", "discord", "ntfy", "browser"}, c) {
			writeErr(w, 400, errors.New("Kanäle sind telegram, discord, ntfy und browser"))
			return
		}
	}
	user := uid(r)
	m := notification{Rule: true, Title: firstNonEmptyStr(title, "Heimdeck"), Body: text, Only: in.Channels}
	writeJSON(w, map[string]bool{"delivered": s.send(user, s.notifyPrefs(user).settings, []notification{m})})
}

// ---- the keys in the settings ----

func (s *Server) handleAPIKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.store.APIKeys(uid(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	writeJSON(w, keys)
}

func (s *Server) handleAddAPIKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name   string   `json:"name"`
		Scopes []string `json:"scopes"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	k := store.APIKey{UserID: uid(r), Name: strings.TrimSpace(in.Name)}
	for _, sc := range apiScopes {
		if slices.Contains(in.Scopes, sc) {
			k.Scopes = append(k.Scopes, sc)
		}
	}
	if k.Name == "" || len([]rune(k.Name)) > 60 {
		writeErr(w, 400, errors.New("Bitte einen Namen angeben (bis 60 Zeichen), z. B. Home Assistant"))
		return
	}
	if len(k.Scopes) == 0 {
		writeErr(w, 400, errors.New("Bitte mindestens ein Recht wählen"))
		return
	}
	key := newAPIKey()
	if err := s.store.AddAPIKey(&k, key); err != nil {
		writeErr(w, 400, err)
		return
	}
	slog.Info("Zugangsschlüssel angelegt", "name", k.Name, "rechte", strings.Join(k.Scopes, ","), "benutzer", s.username(r))
	writeJSON(w, map[string]any{"key": key, "entry": k}) // the only time it is shown
}

func (s *Server) handleDeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	if err := s.store.DeleteAPIKey(uid(r), id); err != nil {
		writeErr(w, 404, errNotFound)
		return
	}
	slog.Info("Zugangsschlüssel gelöscht", "nummer", id, "benutzer", s.username(r))
	writeJSON(w, map[string]bool{"ok": true})
}
