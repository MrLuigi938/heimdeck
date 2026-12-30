package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/heimdeck/heimdeck/internal/camera"
	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/integrations"
	"github.com/heimdeck/heimdeck/internal/logging"
	"github.com/heimdeck/heimdeck/internal/store"
)

// Workflows (automations): "when one of these happens – and these hold –,
// do these steps". Heimdeck checks them every half minute and runs them with
// the rights of the person who made them; the AI may draft one, but never
// runs one. A trigger fires when it becomes true, and again only after it
// was false in between and the workflow's waiting time has passed. A button
// that asks before it runs on the dashboard asks here too – with a Telegram
// button – unless the workflow says to run it without asking; the workflow
// waits for the answer.
//
// Before workflows a rule had one trigger and a list of actions; those are
// read as a workflow with one trigger and the actions as its steps.

const (
	rulesKey    = "_rules"
	ruleLogKey  = "_ruleLog"
	maxRules    = 50
	maxTriggers = 5
	maxConds    = 5
	maxSteps    = 20
	maxRuleLog  = 120     // entries of all workflows together
	maxLogEach  = 25      // … and of one, so a busy one does not push out the others
	maxWait     = 24 * 60 // minutes
	ruleTick    = 30 * time.Second
	ruleAskTTL  = time.Hour
)

type rule struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	On       bool          `json:"on"`
	Triggers []ruleTrigger `json:"triggers"`
	// All: the triggers are joined by "and" – the workflow starts when one of
	// them happens and all the others hold at that moment. Otherwise "or".
	All  bool     `json:"all,omitempty"`
	Only ruleOnly `json:"only"`
	// Layout: where the person put the blocks on the canvas, by block key.
	Layout   map[string]rulePos `json:"layout,omitempty"`
	Conds    []ruleCond         `json:"conds"`
	AnyCond  bool               `json:"anyCond,omitempty"` // one of the conditions is enough, instead of all
	Steps    []ruleAction       `json:"steps"`
	NoAsk    bool               `json:"noAsk"`    // run buttons that normally ask without asking
	Cooldown int                `json:"cooldown"` // minutes before the workflow fires again
	// Before workflows (read, then moved into Triggers and Steps):
	Trigger *ruleTrigger `json:"trigger,omitempty"`
	Actions []ruleAction `json:"actions,omitempty"`
}

type ruleTrigger struct {
	Kind  string `json:"kind"`               // time | every | date | sun | down | up | value | trend | forecast | item | camera | webhook | call | ai | manual
	Name  string `json:"tileName,omitempty"` // the tile's name, for the list
	Time  string `json:"time,omitempty"`     // HH:MM
	Days  []int  `json:"days,omitempty"`     // 0 = Sunday … 6 = Saturday; none = every day
	Tile  int64  `json:"tile,omitempty"`
	For   int    `json:"for,omitempty"`   // minutes a service has to be down
	Stat  string `json:"stat,omitempty"`  // the tile's value, by its label
	Op    string `json:"op,omitempty"`    // > < = != has change
	Value string `json:"value,omitempty"` // e.g. "90 %", "100 GB" or "offen"
	Event string `json:"event,omitempty"` // camera: the kind of event ("Person", "Klingel" …), empty = any; sun: rise or set
	Match string `json:"match,omitempty"` // webhook, item: only messages or entries containing this text
	Gone  bool   `json:"gone,omitempty"`  // item: an entry left the list (a download finished) instead of a new one
	// TileKind: in a template or a shared workflow, the kind of tile meant (sabnzbd|qbittorrent …)
	TileKind string `json:"tileKind,omitempty"`
	// ai: the AI watcher looks at the dashboard every Every minutes with this instruction.
	Prompt string `json:"prompt,omitempty"`
	Every  int    `json:"every,omitempty"`  // also: the minutes of an interval
	Ext    bool   `json:"ext,omitempty"`    // down, up: the public address instead of the service
	Date   string `json:"date,omitempty"`   // date: YYYY-MM-DD, at Time
	Yearly bool   `json:"yearly,omitempty"` // date: every year
	Shift  int    `json:"shift,omitempty"`  // sun: minutes after it, or before (negative)
	Within int    `json:"within,omitempty"` // trend: minutes looked back; forecast: days ahead
}

// rulePos is a block's place on the canvas.
type rulePos struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ruleOnly limits a workflow to a time window (which may pass midnight) and days.
type ruleOnly struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	Days []int  `json:"days,omitempty"`
}

// ruleCond is a condition on another tile: a value, or whether it answers.
type ruleCond struct {
	Kind     string `json:"kind"` // value | online | offline | time | sun; inside a run also failed | result
	Tile     int64  `json:"tile"`
	TileKind string `json:"tileKind,omitempty"`
	Name     string `json:"tileName,omitempty"`
	Stat     string `json:"stat,omitempty"`
	Op       string `json:"op,omitempty"`
	Value    string `json:"value,omitempty"`
	Ext      bool   `json:"ext,omitempty"`   // online, offline: the public address
	Event    string `json:"event,omitempty"` // sun: day or night
	From     string `json:"from,omitempty"`  // time: a window, and days
	To       string `json:"to,omitempty"`
	Days     []int  `json:"days,omitempty"`
}

// ruleAction is one step of a workflow.
type ruleAction struct {
	Kind     string            `json:"kind"` // button | notify | http | scene | wait | until | ask | ai | flag | if
	Tile     int64             `json:"tile,omitempty"`
	Action   string            `json:"action,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	Label    string            `json:"label,omitempty"`   // "Pause · SABnzbd", for the list and messages
	Confirm  string            `json:"confirm,omitempty"` // the button asks before it runs
	Text     string            `json:"text,omitempty"`
	Report   bool              `json:"report,omitempty"`   // add the situation report
	Review   bool              `json:"review,omitempty"`   // add the AI's review of the week
	Channels []string          `json:"channels,omitempty"` // only these channels (telegram, discord, ntfy, browser); none = all
	URL      string            `json:"url,omitempty"`      // http: the address to call
	Method   string            `json:"method,omitempty"`   // http: GET | POST | PUT | PATCH | DELETE
	Headers  string            `json:"headers,omitempty"`  // http: "Name: value" lines
	Pick     string            `json:"pick,omitempty"`     // http: the part of a JSON answer to keep as the result
	Options  []string          `json:"options,omitempty"`  // ask: the answers to choose from
	Flag     string            `json:"flag,omitempty"`     // flag: its name; Op (= + -) and Value say what to do
	Op       string            `json:"op,omitempty"`
	Value    string            `json:"value,omitempty"`
	Retry    int               `json:"retry,omitempty"`  // button, http, ai: try again this often when it fails
	OnFail   string            `json:"onFail,omitempty"` // "stop": the workflow ends here when the step fails
	// In a shared workflow or a template: the tile and camera by name or kind instead of their number.
	TileName   string       `json:"tileName,omitempty"`
	TileKind   string       `json:"tileKind,omitempty"`
	CameraName string       `json:"cameraName,omitempty"`
	Camera     int64        `json:"camera,omitempty"`  // send this camera's picture along (Telegram)
	Scene      string       `json:"scene,omitempty"`   // the scene to start
	Minutes    int          `json:"minutes,omitempty"` // wait; until and ask: at most that long
	If         *ruleCond    `json:"if,omitempty"`      // if, until
	Then       []ruleAction `json:"then,omitempty"`
	Else       []ruleAction `json:"else,omitempty"`
	Button     *int         `json:"button,omitempty"` // from an AI draft: the tile's button by number
}

type ruleLogEntry struct {
	At     int64  `json:"at"`
	Rule   string `json:"rule"`
	Name   string `json:"name"`
	Why    string `json:"why"`
	Result string `json:"result"`
	OK     bool   `json:"ok"`
	// Steps: the same, line by line with the time.
	Steps []logStep `json:"steps,omitempty"`
	Took  int64     `json:"took,omitempty"` // seconds, for a run that waited
	// branches: for a dry run, which way each top-level "if" went.
	branches []bool
}

type logStep struct {
	At   int64  `json:"at"`
	Text string `json:"text"`
}

// ruleEngine is the state between checks.
type ruleEngine struct {
	mu      sync.Mutex
	state   map[string]*ruleState // by user:workflow and user:workflow:trigger
	pending map[string]*ruleAsk
	running map[string]context.CancelFunc // user:workflow while it runs (it may wait); stops it
	last    time.Time                     // the last check round
	since   time.Time                     // the round before: time triggers due since then fire
	nudge   chan struct{}                 // look now, a flag changed
}

type ruleState struct {
	armed     bool // fires when the trigger becomes true
	since     time.Time
	wasDown   bool
	lastFire  time.Time
	minute    string          // the last minute a time trigger fired
	value     string          // the value seen last, for the list
	event     int64           // the newest camera event seen
	started   bool            // the camera's events were looked at once
	items     map[string]bool // item: the entries of the list seen last
	itemsSeen bool
	emptyOnce bool     // the list was empty once – one more round before that counts
	hits      []string // item: found, and not reported yet
	entry     string   // the entry (or message) that started the workflow, for {Eintrag}
	// The AI watcher: when it last asked, whether a question is under way, and the answer.
	watchAt    time.Time
	watchBusy  bool
	watchSeen  bool
	watchAlert bool
	watchWhy   string
	// "changes": the value of the round before.
	valueSeen bool
	valueWas  string
	// trend and forecast: the last answer.
	driftAt    time.Time
	driftHolds bool
	driftWhy   string
	driftOK    bool
}

// ruleAsk waits for a tap on ✅ in Telegram – or, a question with answers of
// its own, on one of them (choice, until the time given).
type ruleAsk struct {
	user   int64
	at     time.Time
	answer chan bool

	choice  chan int
	options int
	until   time.Time
}

var (
	rulesMu   sync.Mutex
	hhmmRe    = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	numUnitRe = regexp.MustCompile(`(-?[0-9][0-9.,]*)\s*([A-Za-zµ%°]*)`)
)

// normalize moves a rule from before workflows into the workflow fields.
func (r *rule) normalize() {
	if r.Trigger != nil {
		if len(r.Triggers) == 0 {
			r.Triggers = []ruleTrigger{*r.Trigger}
		}
		r.Trigger = nil
	}
	if len(r.Actions) > 0 {
		if len(r.Steps) == 0 {
			r.Steps = r.Actions
		}
		r.Actions = nil
	}
	if r.Triggers == nil {
		r.Triggers = []ruleTrigger{}
	}
	if r.Conds == nil {
		r.Conds = []ruleCond{}
	}
	if r.Steps == nil {
		r.Steps = []ruleAction{}
	}
}

// manual says whether the workflow can be started by hand (a scene).
func (r rule) manual() bool {
	return slices.ContainsFunc(r.Triggers, func(t ruleTrigger) bool { return t.Kind == "manual" })
}

// walkSteps calls fn for every step, also those inside "if".
func walkSteps(steps []ruleAction, fn func(a ruleAction)) {
	for _, a := range steps {
		fn(a)
		walkSteps(a.Then, fn)
		walkSteps(a.Else, fn)
	}
}

func (s *Server) rulesOf(user int64) []rule {
	settings, _ := s.store.UserSettings(user)
	var rules []rule
	json.Unmarshal([]byte(settings[rulesKey]), &rules)
	for i := range rules {
		rules[i].normalize()
	}
	return rules
}

func (s *Server) saveRules(user int64, rules []rule) error {
	b, _ := json.Marshal(rules)
	return s.store.SaveUserSettings(user, map[string]string{rulesKey: string(b)})
}

func (s *Server) ruleLog(user int64) []ruleLogEntry {
	settings, _ := s.store.UserSettings(user)
	var log []ruleLogEntry
	json.Unmarshal([]byte(settings[ruleLogKey]), &log)
	return log
}

func (s *Server) addRuleLog(user int64, e ruleLogEntry) {
	rulesMu.Lock()
	defer rulesMu.Unlock()
	all := append([]ruleLogEntry{e}, s.ruleLog(user)...)
	log, each := all[:0:0], map[string]int{}
	for _, x := range all {
		if each[x.Rule]++; each[x.Rule] <= maxLogEach && len(log) < maxRuleLog {
			log = append(log, x)
		}
	}
	b, _ := json.Marshal(log)
	logErr("Automationen protokollieren", s.store.SaveUserSettings(user, map[string]string{ruleLogKey: string(b)}))
}

// ---- checking ----

// Automations checks the workflows of all users every half minute.
func (s *Server) Automations(ctx context.Context) {
	defer logging.Recover("Automationen")
	s.resumeRuns(ctx)
	tick := time.NewTicker(ruleTick)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			s.checkRules(ctx, now)
		case <-s.rules.nudge:
			s.checkRules(ctx, time.Now())
		}
	}
}

func (s *Server) checkRules(ctx context.Context, now time.Time) {
	defer logging.Recover("Automationen")
	s.rules.mu.Lock()
	s.rules.since, s.rules.last = s.rules.last, now
	s.rules.mu.Unlock()
	users, _ := s.store.Users()
	for _, u := range users {
		if u.Disabled || !s.mayAutomate(u.ID) {
			continue
		}
		for _, r := range s.rulesOf(u.ID) {
			if !r.On {
				continue
			}
			if why, fire := s.ruleDueSafe(u.ID, r, now); fire {
				slog.Info("Automation ausgelöst", "regel", r.Name, "benutzer", u.Username, "grund", why)
				go s.runRule(ctx, u.ID, r, why, runAuto)
			}
		}
	}
}

// ruleDueSafe: a workflow that makes the check crash must not keep the ones
// after it – other people's too – from being looked at.
func (s *Server) ruleDueSafe(user int64, r rule, now time.Time) (why string, fire bool) {
	defer logging.Recover("Automation prüfen", "regel", r.Name)
	return s.ruleDue(user, r, now)
}

func dayOK(days []int, now time.Time) bool {
	return len(days) == 0 || slices.Contains(days, int(now.Weekday()))
}

func minutesOf(hhmm string) int {
	return int(hhmm[0]-'0')*600 + int(hhmm[1]-'0')*60 + int(hhmm[3]-'0')*10 + int(hhmm[4]-'0')
}

// ok says whether the workflow may run now.
func (o ruleOnly) ok(now time.Time) bool {
	if !dayOK(o.Days, now) {
		return false
	}
	if !hhmmRe.MatchString(o.From) || !hhmmRe.MatchString(o.To) {
		return true
	}
	m, from, to := now.Hour()*60+now.Minute(), minutesOf(o.From), minutesOf(o.To)
	if from <= to {
		return m >= from && m < to
	}
	return m >= from || m < to // over midnight
}

func (r rule) cooldown() time.Duration {
	if r.Cooldown <= 0 {
		return time.Hour
	}
	return time.Duration(r.Cooldown) * time.Minute
}

func stateKey(user int64, parts ...string) string {
	return strconv.FormatInt(user, 10) + ":" + strings.Join(parts, ":")
}

// ruleState: call with s.rules.mu held.
func (s *Server) ruleState(key string) *ruleState {
	st := s.rules.state[key]
	if st == nil {
		st = &ruleState{armed: true}
		s.rules.state[key] = st
	}
	return st
}

// ruleDue looks at the workflow's triggers and says whether it fires now, and why.
func (s *Server) ruleDue(user int64, r rule, now time.Time) (string, bool) {
	if r.All && len(r.Triggers) > 1 {
		return s.ruleDueAll(user, r, now)
	}
	lang := s.userLang(user)
	wfKey := stateKey(user, r.ID)
	for i, tr := range r.Triggers {
		key := stateKey(user, r.ID, strconv.Itoa(i))
		if tr.Kind == "ai" && !r.Only.ok(now) {
			continue // outside its window the AI is not asked (it may cost money)
		}
		cond, why, ok := s.triggerHolds(user, key, wfKey, tr, now, lang)
		if !ok {
			continue
		}
		var at time.Time
		if isMoment(tr.Kind) {
			at, _, _ = s.momentDue(user, tr, now, lang) // before taking the lock, it takes it too
		}
		s.rules.mu.Lock()
		st, wf := s.ruleState(key), s.ruleState(wfKey)
		if isMoment(tr.Kind) {
			if !cond {
				s.rules.mu.Unlock()
				continue
			}
			// Once at that moment, whatever else says.
			minute := at.Format("2006-01-02 15:04")
			done := st.minute == minute
			first := st.minute == ""
			st.minute = minute
			s.rules.mu.Unlock()
			if done || first && s.ranSince(user, r.ID, why, at) || !r.Only.ok(now) || !s.condsHold(user, lang, r) {
				continue
			}
			s.rules.mu.Lock()
			wf.lastFire, wf.entry = now, ""
			s.rules.mu.Unlock()
			return why, true
		}
		if !cond {
			st.armed = true
			s.rules.mu.Unlock()
			continue
		}
		wait := !wf.lastFire.IsZero() && now.Sub(wf.lastFire) < r.cooldown()
		armed := st.armed || len(st.hits) > 0
		s.rules.mu.Unlock()
		// While the conditions do not hold, the trigger stays armed: the
		// workflow runs as soon as they do (still above 90 % – and now nobody streams).
		if !armed || wait || !r.Only.ok(now) || !s.condsHold(user, lang, r) {
			continue
		}
		s.rules.mu.Lock()
		st.armed, wf.lastFire, st.hits = false, now, nil
		if tr.Kind != "item" && tr.Op != "change" {
			wf.entry = "" // of an entry that waits for its turn
		}
		s.rules.mu.Unlock()
		return why, true
	}
	return "", false
}

// ranSince says whether the workflow already ran for this reason since a time –
// before a restart within the minute of its time trigger.
func (s *Server) ranSince(user int64, id, why string, at time.Time) bool {
	return s.hasRunRecord(user, id) || slices.ContainsFunc(s.ruleLog(user), func(e ruleLogEntry) bool {
		return e.Rule == id && e.Why == why && e.At >= at.Unix()
	})
}

// ruleDueAll: triggers joined by "and". Every trigger is looked at in every
// round (they keep their own state); the workflow fires when all of them hold
// together and did not all hold before – a moment like 20:00 or a camera event
// holds only in the round it happens, a value or an outage while it lasts.
func (s *Server) ruleDueAll(user int64, r rule, now time.Time) (string, bool) {
	lang := s.userLang(user)
	wfKey := stateKey(user, r.ID)
	all := true
	var whys []string
	for i, tr := range r.Triggers {
		if tr.Kind == "ai" && !r.Only.ok(now) {
			all = false
			continue
		}
		key := stateKey(user, r.ID, strconv.Itoa(i))
		cond, why, ok := s.triggerHolds(user, key, wfKey, tr, now, lang)
		s.dropHits(key) // together with others, an entry counts only in its round
		if tr.Kind == "webhook" || tr.Kind == "manual" || tr.Kind == "call" {
			cond, ok = false, true // a message arrives in hookRules; "by hand" never holds by itself
		}
		if !ok || !cond {
			all = false
			continue
		}
		whys = append(whys, why)
	}
	s.rules.mu.Lock()
	wf := s.ruleState(wfKey)
	if !all {
		wf.armed = true
		s.rules.mu.Unlock()
		return "", false
	}
	wait := !wf.lastFire.IsZero() && now.Sub(wf.lastFire) < r.cooldown()
	armed := wf.armed
	s.rules.mu.Unlock()
	if !armed || wait || !r.Only.ok(now) || !s.condsHold(user, lang, r) {
		return "", false
	}
	s.rules.mu.Lock()
	wf.armed, wf.lastFire = false, now
	s.rules.mu.Unlock()
	return strings.Join(whys, " · "), true
}

func (s *Server) dropHits(key string) {
	s.rules.mu.Lock()
	s.ruleState(key).hits = nil
	s.rules.mu.Unlock()
}

// triggerHolds says whether one trigger is true now (ok: it could be looked at).
func (s *Server) triggerHolds(user int64, key, wfKey string, tr ruleTrigger, now time.Time, lang string) (bool, string, bool) {
	switch tr.Kind {
	case "time", "every", "date", "sun":
		_, why, due := s.momentDue(user, tr, now, lang)
		return due, why, due
	case "down", "up":
		t, err := s.store.Tile(tr.Tile)
		if err != nil || !s.ruleTileOK(user, t.ID) {
			return false, "", false
		}
		s.mu.Lock()
		ts, checked := s.latest[t.ID]
		s.mu.Unlock()
		name := t.Name
		if tr.Ext { // over the public address
			if ts.Ext == nil {
				return false, "", false
			}
			ts.Online = ts.Ext.Online
			name += where(lang, "ext")
		}
		if !checked {
			return false, "", false
		}
		s.rules.mu.Lock()
		defer s.rules.mu.Unlock()
		st := s.ruleState(key)
		if ts.Online {
			st.since = time.Time{}
		} else if st.since.IsZero() {
			st.since = now
		}
		down := !ts.Online && now.Sub(st.since) >= time.Duration(max(tr.For, 1))*time.Minute
		if tr.Kind == "down" {
			return down, i18n.T(lang, "%s antwortet seit %d Min. nicht", name, int(now.Sub(st.since).Minutes())), true
		}
		if down {
			st.wasDown = true
		}
		up := ts.Online && st.wasDown
		if up {
			st.wasDown = false
		}
		return up, i18n.T(lang, "%s ist wieder erreichbar", name), true
	case "trend", "forecast":
		return s.driftHolds(user, key, wfKey, tr, now, lang)
	case "value":
		if tr.Op == "change" {
			return s.changeHolds(user, key, wfKey, tr, lang)
		}
		holds, why, value, ok := s.valueHolds(user, tr.Tile, tr.Stat, tr.Op, tr.Value, lang)
		if ok {
			s.rules.mu.Lock()
			s.ruleState(wfKey).value = value
			// "for X minutes": the value has to stay past the limit that long.
			st := s.ruleState(key)
			switch {
			case !holds:
				st.since = time.Time{}
			case st.since.IsZero():
				st.since = now
			}
			if holds && tr.For > 0 {
				mins := int(now.Sub(st.since).Minutes())
				holds = mins >= tr.For
				why += " " + i18n.T(lang, "(seit %d Min.)", mins)
			}
			s.rules.mu.Unlock()
		}
		return holds, why, ok
	case "item":
		return s.itemHolds(user, key, wfKey, tr, lang)
	case "camera":
		t, err := s.store.Tile(tr.Tile)
		if err != nil || !s.ruleTileOK(user, t.ID) {
			return false, "", false
		}
		events := camera.Events(t.ID)
		s.rules.mu.Lock()
		st := s.ruleState(key)
		last := st.event
		for _, e := range events {
			st.event = max(st.event, e.ID) // by number: several events may share a second
		}
		first := !st.started
		st.started = true
		s.rules.mu.Unlock()
		if first {
			return false, "", true // what happened before the workflow ran does not count
		}
		for _, e := range events {
			if e.ID > last && (tr.Event == "" || e.Kind == tr.Event) {
				return true, t.Name + ": " + i18n.T(lang, e.Kind), true
			}
		}
		return false, "", true
	case "ai":
		return s.watchHolds(user, key, tr, now, lang)
	}
	return false, "", false // manual: by hand; webhook: on arrival (hookRules); call: from outside (runCalled)
}

// ruleTileOK says whether the user's workflows may still look at a tile: it is
// on one of their dashboards or shared with them, outside locked and hidden
// groups. Checked on every run – a share can end, a group can be locked after
// the workflow was saved.
func (s *Server) ruleTileOK(user, tile int64) bool {
	_, ok := s.readableTile(user, tile)
	return ok
}

// readableTile is a tile the user's workflows may read; the weather blocks on
// their page count too (they are not in the store).
func (s *Server) readableTile(user, id int64) (store.Tile, bool) {
	tiles, _ := s.aiTiles(s.botRequest(context.Background(), user, i18n.DE))
	for _, t := range tiles {
		if t.ID == id {
			return t, true
		}
	}
	return store.Tile{}, false
}

// timeDue says whether a time trigger's time passed since the last check
// round (not just: whether it is that minute now – a slow round must not let
// it slip by), and which time that was.
func (s *Server) timeDue(tr ruleTrigger, now time.Time) (time.Time, bool) {
	if !hhmmRe.MatchString(tr.Time) {
		return time.Time{}, false
	}
	m := minutesOf(tr.Time)
	at := time.Date(now.Year(), now.Month(), now.Day(), m/60, m%60, 0, 0, now.Location())
	if at.After(now) {
		at = at.AddDate(0, 0, -1) // just after midnight: yesterday's time
	}
	s.rules.mu.Lock()
	from := s.rules.since
	s.rules.mu.Unlock()
	if from.IsZero() || !from.Before(now) || now.Sub(from) > 15*time.Minute {
		from = now.Add(-time.Minute)
	}
	return at, at.After(from) && dayOK(tr.Days, at)
}

// valueHolds compares a tile's value with a limit.
func (s *Server) valueHolds(user, tile int64, stat, op, limit, lang string) (holds bool, why, value string, ok bool) {
	name, value, ok := s.valueOf(user, tile, stat, lang)
	if !ok {
		return
	}
	if holds, ok = compareValue(value, op, limit, lang); !ok {
		return
	}
	return holds, fmt.Sprintf("%s · %s: %s %s %s", name, stat, firstNonEmptyStr(value, "–"), opWord(lang, op), limit), value, true
}

// condHolds says whether a condition holds now, and how it looks.
func (s *Server) condHolds(user int64, lang string, c ruleCond) (bool, string) {
	switch c.Kind {
	case "value":
		holds, why, _, ok := s.valueHolds(user, c.Tile, c.Stat, c.Op, c.Value, lang)
		if !ok {
			return false, i18n.T(lang, "%s: kein Wert", firstNonEmptyStr(c.Name, "?"))
		}
		return holds, why
	case "online", "offline":
		name := firstNonEmptyStr(c.Name, "?")
		if !s.ruleTileOK(user, c.Tile) {
			return false, i18n.T(lang, "%s: nicht mehr erlaubt", name)
		}
		s.mu.Lock()
		ts, checked := s.latest[c.Tile]
		s.mu.Unlock()
		if !checked {
			return false, i18n.T(lang, "%s: noch nicht geprüft", name)
		}
		if c.Ext {
			if ts.Ext == nil {
				return false, i18n.T(lang, "%s: keine öffentliche Adresse", name)
			}
			ts.Online = ts.Ext.Online
			name += where(lang, "ext")
		}
		if ts.Online {
			return c.Kind == "online", i18n.T(lang, "%s ist erreichbar", name)
		}
		return c.Kind == "offline", i18n.T(lang, "%s ist nicht erreichbar", name)
	}
	return s.moreCond(user, lang, c, time.Now())
}

// condsHold: all of the workflow's conditions hold – or, with AnyCond, one.
func (s *Server) condsHold(user int64, lang string, r rule) bool {
	for _, c := range r.Conds {
		if ok, _ := s.condHolds(user, lang, c); ok == r.AnyCond {
			return ok
		}
	}
	return !r.AnyCond || len(r.Conds) == 0
}

// quantity is a number from a tile's value; bytes are counted in bytes.
type quantity struct {
	v, raw float64
	bytes  bool
	unit   string  // the base unit v is in ("W", "Wh"), when the unit has one
	factor float64 // v = raw × factor
}

var byteUnits = map[string]float64{"b": 1, "kb": 1e3, "kib": 1 << 10, "mb": 1e6, "mib": 1 << 20, "gb": 1e9, "gib": 1 << 30, "tb": 1e12, "tib": 1 << 40, "pb": 1e15}

// powerUnits: tiles write 950 W and 1,2 kW, 800 Wh and 1,1 kWh.
var powerUnits = map[string]struct {
	base   string
	factor float64
}{"W": {"W", 1}, "kW": {"W", 1e3}, "MW": {"W", 1e6}, "GW": {"W", 1e9}, "Wh": {"Wh", 1}, "kWh": {"Wh", 1e3}, "MWh": {"Wh", 1e6}, "GWh": {"Wh", 1e9}}

// parseQuantity reads "1.8 TB", "1,8 TB", "92 %", "11.250" … The language
// decides only when a separator could be either (one separator, three digits).
func parseQuantity(s, lang string) (quantity, bool) {
	m := numUnitRe.FindStringSubmatch(s)
	if m == nil {
		return quantity{}, false
	}
	num := strings.TrimRight(m[1], ".,")
	dots, commas := strings.Count(num, "."), strings.Count(num, ",")
	switch {
	case dots > 0 && commas > 0: // the last one is the decimal point
		if strings.LastIndex(num, ".") > strings.LastIndex(num, ",") {
			num = strings.ReplaceAll(num, ",", "")
		} else {
			num = strings.ReplaceAll(strings.ReplaceAll(num, ".", ""), ",", ".")
		}
	case dots+commas == 1:
		sep := "."
		if commas == 1 {
			sep = ","
		}
		after := len(num) - strings.LastIndex(num, sep) - 1
		thousands := after == 3 && ((sep == "." && lang == i18n.DE) || (sep == "," && lang != i18n.DE))
		if thousands {
			num = strings.ReplaceAll(num, sep, "")
		} else {
			num = strings.ReplaceAll(num, ",", ".")
		}
	case dots > 1:
		num = strings.ReplaceAll(num, ".", "")
	case commas > 1:
		num = strings.ReplaceAll(num, ",", "")
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return quantity{}, false
	}
	q := quantity{v: v, raw: v, factor: 1}
	if f, ok := byteUnits[strings.ToLower(m[2])]; ok {
		q.v, q.bytes, q.factor = v*f, true, f
	} else if u, ok := powerUnits[m[2]]; ok {
		q.v, q.unit, q.factor = v*u.factor, u.base, u.factor
	}
	return q, true
}

// compareValue says whether value op threshold holds. With a byte unit on
// both sides the sizes are compared (900 GB < 1 TB), likewise power and energy
// (950 W < 1 kW); otherwise the numbers. "=" and "!=" compare words when the
// threshold is not a number.
func compareValue(value, op, threshold, lang string) (bool, bool) {
	if op == "has" || (op == "=" || op == "!=") && !numericRe.MatchString(threshold) {
		return compareText(value, op, threshold), true
	}
	got, ok1 := parseQuantity(value, lang)
	want, ok2 := parseQuantity(threshold, lang)
	if !ok1 || !ok2 {
		return false, false
	}
	a, b := got.raw, want.raw
	if (got.bytes && want.bytes) || (got.unit != "" && got.unit == want.unit) {
		a, b = got.v, want.v
	}
	switch op {
	case "<":
		return a < b, true
	case "=":
		return a == b, true
	case "!=":
		return a != b, true
	}
	return a > b, true
}

// ---- running ----

type runMode int

const (
	runAuto   runMode = iota // by a trigger
	runByHand                // started by a person: that is the confirmation of its buttons
	runDry                   // a dry run: says what would happen, does nothing
)

// sceneDepthKey counts scenes started by scenes, against endless loops.
type sceneDepthKey struct{}

// wfRun is one run of a workflow.
type wfRun struct {
	s         *Server
	ctx       context.Context
	user      int64
	lang      string
	r         rule
	why       string
	mode      runMode
	lines     []string // for the notification
	results   []string // for the log (or the dry run)
	pictures  []int64
	ok        bool
	tiles     []store.Tile                   // the tiles it may read, for building blocks
	widgets   map[int64]*integrations.Widget // read once per run
	branches  []bool                         // the answers of the top-level "if" steps, in order (for the canvas)
	entry     string                         // the entry or message that started it, for {Eintrag}
	started   time.Time
	stopped   bool      // the rest is not run (the person may not any more)
	persisted bool      // a record of where it stands is kept (it waited)
	sends     []runSend // messages, by the channels they go to
	times     []int64   // when each of the results came, for the log
	// What the last step brought ({Ergebnis}) and whether it failed.
	result     string
	lastFailed bool
	goOnUntil  time.Time // continued after a restart: until when the step waits
}

// runSend is a message of a run for some channels (none: all).
type runSend struct {
	text     string
	channels []string
}

// runRule runs the workflow's steps and notes the run in the log.
func (s *Server) runRule(ctx context.Context, user int64, r rule, why string, mode runMode) ruleLogEntry {
	return s.runRuleFrom(ctx, user, r, why, mode, nil, "")
}

// runRuleFrom runs a workflow – from the start, or (from) where a run stood
// when Heimdeck stopped. entry is the message that started it, if one did.
func (s *Server) runRuleFrom(ctx context.Context, user int64, r rule, why string, mode runMode, from *runRecord, entry string) ruleLogEntry {
	defer logging.Recover("Automationen")
	lang := s.userLang(user)
	if from != nil {
		why, mode = from.Why, runMode(from.Mode)
	} else if mode == runByHand {
		why = i18n.T(lang, "Von Hand gestartet")
	}
	key := stateKey(user, r.ID)
	if mode != runDry && !s.mayAutomate(user) {
		return ruleLogEntry{At: time.Now().Unix(), Rule: r.ID, Name: r.Name, Why: why, Result: "⚠ " + i18n.T(lang, errAutomationsAdmins.Error()), OK: false}
	}
	if mode != runDry {
		var stop context.CancelFunc
		ctx, stop = context.WithCancel(ctx)
		defer stop()
		s.rules.mu.Lock()
		_, busy := s.rules.running[key]
		if !busy {
			s.rules.running[key] = stop
		}
		s.rules.mu.Unlock()
		if busy {
			if depth, _ := ctx.Value(sceneDepthKey{}).(int); depth > 0 {
				// Started by a scene it started itself: a loop.
				return ruleLogEntry{At: time.Now().Unix(), Rule: r.ID, Name: r.Name, Why: why, Result: "⚠ " + i18n.T(lang, "Szenen starten sich hier zu tief ineinander – abgebrochen"), OK: false}
			}
			return ruleLogEntry{At: time.Now().Unix(), Rule: r.ID, Name: r.Name, Why: why, Result: i18n.T(lang, "läuft schon – dieser Start wurde ausgelassen"), OK: true}
		}
		defer func() {
			s.rules.mu.Lock()
			delete(s.rules.running, key)
			s.rules.mu.Unlock()
		}()
	}
	run := &wfRun{s: s, ctx: ctx, user: user, lang: lang, r: r, why: why, mode: mode, ok: true, started: time.Now()}
	if from != nil {
		run.entry, run.results, run.ok, run.started, run.persisted = from.Entry, from.Results, from.OK, time.Unix(from.Started, 0), true
		run.times, run.result, run.lastFailed = from.Times, from.Result, from.Failed
	} else if entry != "" {
		run.entry = entry
	} else if mode == runAuto {
		s.rules.mu.Lock()
		if st := s.rules.state[key]; st != nil {
			run.entry, st.entry = st.entry, ""
		}
		s.rules.mu.Unlock()
	}
	if r.watches() && !onlyReports(r.Steps) {
		// Saving refuses this already; a workflow from before is stopped here.
		run.fail(i18n.T(lang, "Ein Workflow mit KI-Wächter darf nur Nachrichten schicken"))
	} else if from != nil {
		run.resume(from)
	} else {
		run.steps(r.Steps, 0, stepPlace{branch: -1})
	}
	if mode != runDry && ctx.Err() != nil && s.hasRunRecord(user, r.ID) {
		// Heimdeck is stopping: the run goes on where it stands after the next start.
		return ruleLogEntry{At: time.Now().Unix(), Rule: r.ID, Name: r.Name, Why: why, Result: i18n.T(lang, "wird nach dem Neustart fortgesetzt"), OK: true}
	}
	if run.persisted {
		s.dropRunRecord(user, r.ID)
	}
	if mode != runDry {
		run.flush()
		for _, cam := range run.pictures {
			if err := s.sendCameraTelegram(ctx, user, lang, cam); err != nil {
				run.fail("📹 " + err.Error())
			} else {
				run.results = append(run.results, "📹 "+i18n.T(lang, "Kamerabild"))
			}
		}
	}
	sep := " · "
	if mode == runDry {
		sep = "\n"
	}
	e := ruleLogEntry{At: time.Now().Unix(), Rule: r.ID, Name: r.Name, Why: why, Result: strings.Join(run.results, sep), OK: run.ok, branches: run.branches}
	if mode != runDry {
		run.stamp()
		for i, line := range run.results {
			e.Steps = append(e.Steps, logStep{At: run.times[i], Text: line})
		}
		if took := time.Since(run.started); took >= 10*time.Second {
			e.Took = int64(took.Seconds())
		}
		s.addRuleLog(user, e)
	}
	return e
}

// stamp notes the time for the lines that came since the last time.
func (w *wfRun) stamp() {
	for len(w.times) < len(w.results) {
		w.times = append(w.times, time.Now().Unix())
	}
	w.times = w.times[:len(w.results)]
}

func (w *wfRun) fail(msg string) {
	w.ok = false
	w.results = append(w.results, "⚠ "+msg)
	w.lines = append(w.lines, "⚠ "+msg)
}

// flush sends the run's messages: one per set of channels, each with why it
// started; problems go along with every message (or alone, without one).
func (w *wfRun) flush() {
	type group struct {
		channels []string
		lines    []string
	}
	var groups []*group
	byKey := map[string]*group{}
	for _, m := range w.sends {
		k := strings.Join(m.channels, ",")
		g := byKey[k]
		if g == nil {
			g = &group{channels: m.channels}
			byKey[k] = g
			groups = append(groups, g)
		}
		g.lines = append(g.lines, m.text)
	}
	var problems []string
	for _, l := range w.lines {
		if strings.HasPrefix(l, "⚠ ") {
			problems = append(problems, l)
		}
	}
	if len(groups) == 0 && len(problems) > 0 {
		groups = append(groups, &group{})
	}
	undelivered := false
	for _, g := range groups {
		body := strings.Join(append(append([]string{w.why}, g.lines...), problems...), "\n\n")
		if !w.s.send(w.user, w.s.notifyPrefs(w.user).settings, []notification{{Rule: true, Title: w.r.Name, Body: body, Only: g.channels}}) {
			undelivered = true
		}
	}
	if undelivered {
		w.fail(i18n.T(w.lang, "Nachricht nicht zugestellt – kein Kanal eingerichtet oder nicht erreichbar"))
	}
}

// stepPlace says where a list of steps is in the workflow, so a run can be
// continued there: the top-level list (branch -1) or a branch (0 "then",
// 1 "else") of the top-level step top; offset is the list's first index.
type stepPlace struct {
	top, branch, offset int
}

func (p stepPlace) at(k int) []int {
	if p.branch < 0 {
		return []int{p.offset + k}
	}
	return []int{p.top, p.branch, p.offset + k}
}

func (w *wfRun) steps(list []ruleAction, depth int, place stepPlace) {
	s, lang := w.s, w.lang
	dry := w.mode == runDry
	for k, a := range list {
		pos := place.at(k)
		w.stamp()
		if w.stopped {
			return
		}
		if w.ctx.Err() != nil {
			w.fail(i18n.T(lang, "abgebrochen"))
			return
		}
		switch a.Kind {
		case "notify":
			text := w.fill(strings.TrimSpace(a.Text))
			if dry {
				what := firstNonEmptyStr(text, i18n.T(lang, "Lagebericht"))
				if a.Review && text == "" {
					what = i18n.T(lang, "Wochenrückblick")
				}
				w.results = append(w.results, "✉ "+i18n.T(lang, "würde senden: %s", what))
				continue
			}
			if a.Report {
				rctx, cancel := context.WithTimeout(w.ctx, tgAnswerTime)
				rep, err := s.statusReport(rctx, w.user, lang)
				cancel()
				if err != nil {
					rep = "⚠ " + err.Error()
				}
				text = strings.TrimSpace(text + "\n\n" + rep)
			}
			if a.Review {
				rctx, cancel := context.WithTimeout(w.ctx, tgAnswerTime)
				rep, err := s.weekReview(rctx, w.user, lang)
				cancel()
				if err != nil {
					rep = "⚠ " + err.Error()
				}
				text = strings.TrimSpace(text + "\n\n" + rep)
			}
			if text != "" {
				w.sends = append(w.sends, runSend{text: text, channels: a.Channels})
			}
			w.results = append(w.results, "✉ "+i18n.T(lang, "Nachricht"))
			if a.Camera != 0 {
				w.pictures = append(w.pictures, a.Camera)
			}
		case "http":
			w.stepHTTP(a, pos)
		case "scene":
			scene, found := s.sceneOf(w.user, a.Scene)
			sceneDepth, _ := w.ctx.Value(sceneDepthKey{}).(int)
			switch {
			case !found:
				w.fail(i18n.T(lang, "Die Szene gibt es nicht mehr"))
			case !scene.On:
				w.fail(i18n.T(lang, "Die Szene ist ausgeschaltet"))
			case sceneDepth >= 3 || scene.ID == w.r.ID:
				w.fail(i18n.T(lang, "Szenen starten sich hier zu tief ineinander – abgebrochen"))
			case dry:
				w.results = append(w.results, "🎬 "+i18n.T(lang, "würde starten: %s", scene.Name))
			default:
				mode := w.mode
				if hasWait(scene.Steps) {
					w.sendNow() // not only once the scene is over
				}
				w.persist(pos, time.Time{}, false) // after a restart: on with the step after the scene
				e := s.runRule(context.WithValue(w.ctx, sceneDepthKey{}, sceneDepth+1), w.user, scene, i18n.T(lang, "Gestartet von „%s“", w.r.Name), mode)
				w.results = append(w.results, "🎬 "+scene.Name)
				if !e.OK {
					w.ok = false
				}
			}
		case "button":
			ask := a.Confirm != "" && !w.r.NoAsk && w.mode == runAuto
			if dry {
				line := "▶ " + i18n.T(lang, "würde drücken: %s", a.Label)
				if a.Confirm != "" && !w.r.NoAsk {
					line += " (" + i18n.T(lang, "fragt vorher in Telegram") + ")"
				}
				w.results = append(w.results, line)
				continue
			}
			if ask {
				w.sendNow()
				w.persist(pos, time.Now(), true) // after a restart: ask again
				yes, err := s.askAndWait(w.ctx, w.user, w.r, w.why, a, lang)
				switch {
				case err != nil:
					w.fail(a.Label + ": " + err.Error())
					continue
				case !yes:
					w.results = append(w.results, "✖ "+i18n.T(lang, "%s: abgelehnt oder keine Antwort", a.Label))
					continue
				}
			}
			w.passed(pos)
			err := w.tries(a, func() error {
				return s.botAction(w.ctx, w.user, lang, proposal{TileID: a.Tile, Action: a.Action, Params: a.Params, Label: a.Label})
			})
			if err != nil {
				w.fail(a.Label + ": " + err.Error())
				if ask {
					s.tgNotice(w.ctx, w.user, "⚠ "+a.Label+": "+err.Error())
				}
			} else {
				w.results = append(w.results, "✅ "+a.Label)
				if ask {
					s.tgNotice(w.ctx, w.user, "✅ "+a.Label)
				}
			}
			w.went(a, err != nil)
		case "wait":
			m := min(max(a.Minutes, 1), maxWait)
			if dry {
				w.results = append(w.results, "⏳ "+i18n.T(lang, "würde %d Min. warten", m))
				continue
			}
			// What came before goes out now; where the run stands is kept.
			w.sendNow()
			wake := time.Now().Add(time.Duration(m) * time.Minute)
			w.results = append(w.results, "⏳ "+i18n.T(lang, "%d Min. gewartet", m))
			w.persist(pos, wake, false)
			sleepCtx(w.ctx, time.Until(wake))
			if !w.mayGoOn() {
				return
			}
		case "until":
			w.stepUntil(a, pos)
		case "ask":
			w.stepAsk(a, pos)
		case "ai":
			w.stepAI(a, pos)
		case "flag":
			w.stepFlag(a, pos)
		case "if":
			if a.If == nil || depth >= 2 {
				continue
			}
			if dry && (a.If.Kind == "failed" || a.If.Kind == "result") {
				// Only a real run knows how the step before it went.
				_, desc := w.condHolds(*a.If)
				w.note("❓ " + desc + " → " + i18n.T(lang, "entscheidet sich erst im Lauf"))
				if depth == 0 {
					w.branches = append(w.branches, false)
				}
				continue
			}
			holds, desc := w.condHolds(*a.If)
			answer := i18n.T(lang, "nein")
			if holds {
				answer = i18n.T(lang, "ja")
			}
			w.results = append(w.results, "❓ "+desc+" → "+answer)
			if depth == 0 {
				w.branches = append(w.branches, holds)
			}
			if holds {
				w.steps(a.Then, depth+1, stepPlace{top: pos[len(pos)-1], branch: 0})
			} else {
				w.steps(a.Else, depth+1, stepPlace{top: pos[len(pos)-1], branch: 1})
			}
		}
	}
}

// stopRuns stops the runs of a workflow (key user:id) or, with a key ending
// in ":", all runs of a user – the workflow was changed or deleted, the
// account locked.
func (s *Server) stopRuns(key string) {
	// The records first: a run stopped on purpose is not continued after a restart.
	if user, id, ok := strings.Cut(key, ":"); ok {
		if uid, err := strconv.ParseInt(user, 10, 64); err == nil {
			s.dropRunRecord(uid, id)
		}
	}
	s.rules.mu.Lock()
	defer s.rules.mu.Unlock()
	for k, stop := range s.rules.running {
		if k == key || strings.HasSuffix(key, ":") && strings.HasPrefix(k, key) {
			stop()
		}
	}
}

// hasWait says whether a run may take a while.
func hasWait(steps []ruleAction) bool {
	wait := false
	walkSteps(steps, func(a ruleAction) {
		wait = wait || a.Retry > 0 || slices.Contains([]string{"wait", "until", "ask", "ai", "scene"}, a.Kind)
	})
	return wait
}

// askID names a question behind a button in Telegram. Random, not counted: the
// buttons stay in the chat over a restart, and an old one must never answer a
// new question.
func askID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// askAndWait asks in Telegram whether to press a button and waits for the answer.
func (s *Server) askAndWait(ctx context.Context, user int64, r rule, why string, a ruleAction, lang string) (bool, error) {
	chat := strings.TrimSpace(s.settingsFor(user)["telegramChat"])
	token := s.notifySecrets(user).TelegramToken
	if chat == "" || token == "" {
		return false, errors.New(i18n.T(lang, "braucht eine Bestätigung – dafür Telegram einrichten oder bei der Regel „ohne Nachfrage“ wählen"))
	}
	if _, running := s.botChats(token); !running {
		return false, errors.New(i18n.T(lang, "braucht eine Bestätigung über Telegram, aber der Bot läuft gerade nicht"))
	}
	ask := &ruleAsk{user: user, at: time.Now(), answer: make(chan bool, 1)}
	s.rules.mu.Lock()
	id := askID()
	s.rules.pending[id] = ask
	for k, p := range s.rules.pending {
		if time.Since(p.at) > ruleAskTTL && time.Now().After(p.until) {
			delete(s.rules.pending, k)
		}
	}
	s.rules.mu.Unlock()
	defer func() {
		s.rules.mu.Lock()
		delete(s.rules.pending, id)
		s.rules.mu.Unlock()
	}()
	text := "⚙️ " + i18n.T(lang, "Regel „%s“", r.Name) + "\n" + why + "\n\n" + i18n.T(lang, "Soll ich das ausführen?") + "\n• " + a.Label
	body := map[string]any{"chat_id": chat, "text": text, "reply_markup": map[string]any{"inline_keyboard": [][]map[string]string{{
		{"text": "✅ " + i18n.T(lang, "Ausführen"), "callback_data": "r:" + id},
		{"text": i18n.T(lang, "Abbrechen"), "callback_data": "x:" + id},
	}}}}
	if err := tgCall(ctx, token, "sendMessage", body, nil); err != nil {
		return false, errors.New(logging.Redact(err.Error()))
	}
	timer := time.NewTimer(ruleAskTTL)
	defer timer.Stop()
	select {
	case yes := <-ask.answer:
		return yes, nil
	case <-timer.C:
		return false, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// answerRule hands a tap in Telegram to the workflow waiting for it.
func (s *Server) answerRule(ctx context.Context, user int64, id string, yes bool, lang string) string {
	s.rules.mu.Lock()
	ask := s.rules.pending[id]
	if ask == nil || ask.answer == nil || ask.user != user || time.Since(ask.at) > ruleAskTTL {
		s.rules.mu.Unlock()
		return i18n.T(lang, "Diese Aktion ist abgelaufen – frag bitte nochmal.")
	}
	delete(s.rules.pending, id)
	s.rules.mu.Unlock()
	ask.answer <- yes
	if !yes {
		return i18n.T(lang, "Abgebrochen")
	}
	return "⏳ " + i18n.T(lang, "Wird ausgeführt …")
}

// tgNotice sends a short note to the user's Telegram chat (after a confirmation).
func (s *Server) tgNotice(ctx context.Context, user int64, text string) {
	chat := strings.TrimSpace(s.settingsFor(user)["telegramChat"])
	token := s.notifySecrets(user).TelegramToken
	if chat == "" || token == "" {
		return
	}
	if err := tgCall(ctx, token, "sendMessage", map[string]any{"chat_id": chat, "text": text}, nil); err != nil {
		slog.Warn("Telegram-Hinweis nicht gesendet", "fehler", logging.Redact(err.Error()))
	}
}

// rulesAsk says whether a user has workflows that may ask in Telegram, or
// scenes to start with /szene – then the bot has to listen even without the AI.
func (s *Server) rulesAsk(user int64) bool {
	if !s.mayAutomate(user) {
		return false
	}
	for _, r := range s.rulesOf(user) {
		if !r.On {
			continue
		}
		if r.manual() {
			return true
		}
		asks := false
		walkSteps(r.Steps, func(a ruleAction) {
			asks = asks || a.Kind == "ask" || a.Kind == "button" && a.Confirm != "" && !r.NoAsk
		})
		if asks {
			return true
		}
	}
	return false
}

// ---- scenes ----

// sceneOf finds one of the user's scenes (workflows started by hand) by ID or name.
func (s *Server) sceneOf(user int64, idOrName string) (rule, bool) {
	q := strings.TrimSpace(idOrName)
	for _, r := range s.rulesOf(user) {
		if r.manual() && (r.ID == q || strings.EqualFold(r.Name, q)) {
			return r, true
		}
	}
	return rule{}, false
}

// scenes are the user's scenes that are on, matching a name if one is given.
func (s *Server) scenes(user int64, name string) []rule {
	q := strings.ToLower(strings.TrimSpace(name))
	var out, exact []rule
	for _, r := range s.rulesOf(user) {
		if !r.manual() || !r.On {
			continue
		}
		n := strings.ToLower(r.Name)
		if q == "" || strings.Contains(n, q) {
			out = append(out, r)
		}
		if q != "" && n == q {
			exact = append(exact, r)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return out
}

// startScene runs a scene a person started (Telegram, the scene tile): their
// start counts as the confirmation of its buttons. A scene that waits runs on
// in the background.
func (s *Server) startScene(ctx context.Context, user int64, r rule, how string) ruleLogEntry {
	slog.Info("Szene gestartet", "szene", r.Name, "benutzer", s.usernameOf(user), "über", how)
	if hasWait(r.Steps) {
		go s.runRule(context.WithoutCancel(ctx), user, r, "", runByHand)
		lang := s.userLang(user)
		return ruleLogEntry{Rule: r.ID, Name: r.Name, Result: i18n.T(lang, "Gestartet – das Protokoll zeigt, was passiert"), OK: true}
	}
	return s.runRule(ctx, user, r, "", runByHand)
}

// hookRules runs the workflows waiting for a message on this webhook tile.
func (s *Server) hookRules(tileID int64, m integrations.HookMessage) {
	defer logging.Recover("Automationen")
	users, _ := s.store.Users()
	now := time.Now()
	text := strings.ToLower(m.Title + " " + m.Text + " " + m.Value)
	for _, u := range users {
		if u.Disabled || !s.mayAutomate(u.ID) {
			continue
		}
		lang := s.userLang(u.ID)
		for _, r := range s.rulesOf(u.ID) {
			if !r.On || !r.Only.ok(now) {
				continue
			}
			i := slices.IndexFunc(r.Triggers, func(tr ruleTrigger) bool {
				return tr.Kind == "webhook" && tr.Tile == tileID && strings.Contains(text, strings.ToLower(tr.Match))
			})
			if i < 0 || !s.ruleTileOK(u.ID, tileID) || !s.condsHold(u.ID, lang, r) {
				continue
			}
			if r.All && !s.othersHold(u.ID, r, i, now, lang) {
				continue
			}
			s.rules.mu.Lock()
			wf := s.ruleState(stateKey(u.ID, r.ID))
			wait := !wf.lastFire.IsZero() && now.Sub(wf.lastFire) < r.cooldown()
			if !wait {
				wf.lastFire = now
			}
			s.rules.mu.Unlock()
			if wait {
				continue
			}
			why := "📨 " + r.Triggers[i].Name + ": " + strings.TrimSpace(firstNonEmptyStr(m.Title, m.Text, m.Value))
			entry := strings.TrimSpace(firstNonEmptyStr(m.Title, m.Text, m.Value))
			slog.Info("Automation ausgelöst", "regel", r.Name, "benutzer", u.Username, "grund", why)
			go s.runRuleFrom(context.Background(), u.ID, r, why, runAuto, nil, entry)
		}
	}
}

// othersHold says whether all triggers but one hold now (a webhook of a
// workflow with "and" has just arrived).
func (s *Server) othersHold(user int64, r rule, except int, now time.Time, lang string) bool {
	for j, tr := range r.Triggers {
		if j == except {
			continue
		}
		if tr.Kind == "webhook" || tr.Kind == "manual" || tr.Kind == "call" || isMoment(tr.Kind) || tr.Kind == "camera" {
			return false // another moment does not fall on the same instant
		}
		cond, _, ok := s.triggerHolds(user, stateKey(user, r.ID, strconv.Itoa(j)), stateKey(user, r.ID), tr, now, lang)
		s.dropHits(stateKey(user, r.ID, strconv.Itoa(j)))
		if !ok || !cond {
			return false
		}
	}
	return true
}

// sendCameraTelegram sends a camera's current picture to the user's Telegram chat.
func (s *Server) sendCameraTelegram(ctx context.Context, user int64, lang string, cam int64) error {
	chat := strings.TrimSpace(s.settingsFor(user)["telegramChat"])
	token := s.notifySecrets(user).TelegramToken
	if chat == "" || token == "" {
		return errors.New(i18n.T(lang, "Kamerabilder gehen nur über Telegram – dort einrichten"))
	}
	pic, err := s.cameraPicture(ctx, user, lang, cam)
	if err != nil {
		return err
	}
	caption := "📹 " + pic.name + " · " + pic.taken.In(time.Local).Format("15:04:05")
	method, field, file := "sendPhoto", "photo", "camera.jpg"
	if pic.ct == "video/mp4" {
		method, field, file = "sendAnimation", "animation", "camera.mp4"
	}
	if err := tgUpload(ctx, token, method, map[string]string{"chat_id": chat, "caption": caption}, field, file, pic.ct, pic.data); err != nil {
		slog.Warn("Kamerabild für eine Automation nicht gesendet", "fehler", logging.Redact(err.Error()))
		return errors.New(i18n.T(lang, "Das Kamerabild ließ sich nicht an Telegram schicken."))
	}
	return nil
}
