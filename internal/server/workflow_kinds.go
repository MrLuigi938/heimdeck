package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/integrations"
	"github.com/heimdeck/heimdeck/internal/store"
)

// More of what a workflow can look at: texts, the sun, intervals and dates,
// the public address, values that change or drift, and the person's own flags.

// ---- moments: a time of day, an interval, a date, the sun ----

func isMoment(kind string) bool {
	return kind == "time" || kind == "every" || kind == "date" || kind == "sun"
}

// passed says whether a moment came since the last check round (not just:
// whether it is that minute now – a slow round must not let it slip by).
func (s *Server) passed(at, now time.Time) bool {
	s.rules.mu.Lock()
	from := s.rules.since
	s.rules.mu.Unlock()
	if from.IsZero() || !from.Before(now) || now.Sub(from) > 15*time.Minute {
		from = now.Add(-time.Minute)
	}
	return at.After(from) && !at.After(now)
}

// momentDue says whether a moment's trigger is due, and which moment it was.
func (s *Server) momentDue(user int64, tr ruleTrigger, now time.Time, lang string) (time.Time, string, bool) {
	switch tr.Kind {
	case "time":
		at, due := s.timeDue(tr, now)
		return at, i18n.T(lang, "Es ist %s", tr.Time), due
	case "every":
		if tr.Every < 1 {
			return time.Time{}, "", false
		}
		// Counted from midnight: every 15 minutes means :00, :15, :30 …
		k := (now.Hour()*60 + now.Minute()) / tr.Every
		at := time.Date(now.Year(), now.Month(), now.Day(), 0, k*tr.Every, 0, 0, now.Location())
		return at, everyText(lang, tr.Every), s.passed(at, now)
	case "date":
		at, ok := dateAt(tr, now)
		return at, i18n.T(lang, "Es ist der %s, %s", at.Format("02.01.2006"), tr.Time), ok && s.passed(at, now)
	case "sun":
		lat, lon, ok := s.sunPlace(user, tr.Tile, lang)
		if !ok {
			return time.Time{}, "", false
		}
		// With a shift, the moment may fall on the day before or after.
		for d := -1; d <= 1; d++ {
			rise, set, ok := integrations.SunTimes(lat, lon, now.AddDate(0, 0, d))
			if !ok {
				continue
			}
			at := rise
			if tr.Event == "set" {
				at = set
			}
			at = at.Add(time.Duration(tr.Shift) * time.Minute)
			if s.passed(at, now) && dayOK(tr.Days, at) {
				return at, sunText(lang, tr.Event, tr.Shift) + " (" + at.Format("15:04") + ")", true
			}
		}
	}
	return time.Time{}, "", false
}

func everyText(lang string, m int) string {
	switch {
	case m == 60:
		return i18n.T(lang, "Jede Stunde")
	case m%60 == 0:
		return i18n.T(lang, "Alle %d Stunden", m/60)
	}
	return i18n.T(lang, "Alle %d Minuten", m)
}

func sunText(lang, event string, shift int) string {
	what := i18n.T(lang, "Sonnenaufgang")
	if event == "set" {
		what = i18n.T(lang, "Sonnenuntergang")
	}
	switch {
	case shift < 0:
		return i18n.T(lang, "%d Min. vor %s", -shift, what)
	case shift > 0:
		return i18n.T(lang, "%d Min. nach %s", shift, what)
	}
	return what
}

// dateAt is the moment of a date trigger; a yearly one in this year.
func dateAt(tr ruleTrigger, now time.Time) (time.Time, bool) {
	d, err := time.ParseInLocation("2006-01-02 15:04", tr.Date+" "+tr.Time, now.Location())
	if err != nil {
		return time.Time{}, false
	}
	if tr.Yearly {
		at := time.Date(now.Year(), d.Month(), d.Day(), d.Hour(), d.Minute(), 0, 0, now.Location())
		if at.Day() != d.Day() { // 29 February in a common year: the last day of the month
			at = at.AddDate(0, 0, -1)
		}
		return at, true
	}
	return d, true
}

var sunPlaces sync.Map // tile → [2]float64, when the place cannot be looked up right now

// sunPlace is where the sun is looked at: the place of a weather tile.
func (s *Server) sunPlace(user, tile int64, lang string) (lat, lon float64, ok bool) {
	t, found := s.readableTile(user, tile)
	if !found || t.Integration != "weather" {
		return 0, 0, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	key := t.Config["place"]
	lat, lon, err := integrations.WeatherCoords(ctx, s.instance(t, lang))
	if err != nil {
		if v, ok := sunPlaces.Load(key); ok {
			p := v.([2]float64)
			return p[0], p[1], true
		}
		return 0, 0, false
	}
	sunPlaces.Store(key, [2]float64{lat, lon})
	return lat, lon, true
}

// ---- comparing ----

// numericRe: a limit that is a number, with a unit or without.
var numericRe = regexp.MustCompile(`^\s*-?[0-9][0-9.,]*\s*[A-Za-zµ%°/²³]{0,8}\s*$`)

func validOp(op string) string {
	switch op {
	case "<", "=", "!=", "has", "change":
		return op
	}
	return ">"
}

// compareText is "=", "!=" and "has" for values that are words (a window that
// is "open", a machine that is "running").
func compareText(value, op, want string) bool {
	switch op {
	case "has":
		return strings.Contains(strings.ToLower(value), strings.ToLower(strings.TrimSpace(want)))
	case "!=":
		return !sameLabel(strings.TrimSpace(value), strings.TrimSpace(want))
	}
	return sameLabel(strings.TrimSpace(value), strings.TrimSpace(want))
}

func opWord(lang, op string) string {
	switch op {
	case "!=":
		return "≠"
	case "has":
		return i18n.T(lang, "enthält")
	case "<", "=":
		return op
	}
	return ">"
}

// changeHolds: the value is another one than in the round before. A change
// during the waiting time is kept until the workflow may run.
func (s *Server) changeHolds(user int64, key, wfKey string, tr ruleTrigger, lang string) (bool, string, bool) {
	t, value, ok := s.valueOf(user, tr.Tile, tr.Stat, lang)
	if !ok {
		return false, "", false
	}
	s.rules.mu.Lock()
	defer s.rules.mu.Unlock()
	st := s.ruleState(key)
	s.ruleState(wfKey).value = value
	if !st.valueSeen {
		st.valueSeen, st.valueWas = true, value
		return false, "", true
	}
	if value != st.valueWas {
		if len(st.hits) == 0 {
			st.hits = []string{st.valueWas}
		}
		st.valueWas = value
	}
	if len(st.hits) == 0 || st.hits[0] == value { // changed back in the meantime
		st.hits = nil
		return false, "", true
	}
	s.ruleState(wfKey).entry = value
	return true, fmt.Sprintf("%s · %s: %s → %s", t, tr.Stat, firstNonEmptyStr(st.hits[0], "–"), firstNonEmptyStr(value, "–")), true
}

// valueOf is a value of a tile (its name too), or of a flag.
func (s *Server) valueOf(user, tile int64, stat, lang string) (name, value string, ok bool) {
	if tile == flagsTile {
		f, ok := s.flagsOf(user)[stat]
		return i18n.T(lang, "Merker"), f.Value, ok
	}
	t, found := s.readableTile(user, tile)
	if !found {
		return "", "", false
	}
	w, pending, err := s.widgetRecent(t, lang, 8*time.Second)
	if pending || err != nil || w == nil {
		return t.Name, "", false
	}
	w = hideParts(w, t.Hide, lang) // a value the owner hid is not there
	for _, st := range w.Stats {
		if sameLabel(st.Label, stat) { // saved in the language the person used then
			return t.Name, st.Value, true
		}
	}
	return t.Name, "", false
}

// ---- flags ----

// Flags ("Merker") are the person's own values – "holiday: on", "washed: 3" –
// which workflows set and read, the page shows and other programs may change.
// Workflows see them as the values of a tile of their own.
const (
	flagsTile  = int64(-1) << 52 // no tile and no block has this number (and JavaScript can hold it)
	flagsKey   = "_wfFlags"
	maxFlags   = 50
	maxFlagLen = 200
)

type flag struct {
	Value string `json:"value"`
	At    int64  `json:"at"` // when it changed last
}

var flagsMu sync.Mutex

var errFlagName = errors.New("Bitte dem Merker einen Namen geben (bis 40 Zeichen, ohne { } · :)")

func flagName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || len([]rune(name)) > 40 || strings.ContainsAny(name, "{}·:/\\") {
		return "", errFlagName
	}
	return name, nil
}

func (s *Server) flagsOf(user int64) map[string]flag {
	settings, _ := s.store.UserSettings(user)
	out := map[string]flag{}
	json.Unmarshal([]byte(settings[flagsKey]), &out)
	return out
}

func (s *Server) changeFlags(user int64, change func(map[string]flag) error) error {
	flagsMu.Lock()
	defer flagsMu.Unlock()
	flags := s.flagsOf(user)
	if err := change(flags); err != nil {
		return err
	}
	b, _ := json.Marshal(flags)
	return s.store.SaveUserSettings(user, map[string]string{flagsKey: string(b)})
}

// setFlag changes a flag: "=" sets it, "+" and "-" count. It returns the new
// value; workflows waiting for it are looked at right away.
func (s *Server) setFlag(user int64, name, op, value string) (string, error) {
	name, err := flagName(name)
	if err != nil {
		return "", err
	}
	value = clip(value, maxFlagLen)
	err = s.changeFlags(user, func(flags map[string]flag) error {
		old, known := flags[name]
		if !known {
			for k := range flags { // "Holiday" and "holiday" are the same
				if strings.EqualFold(k, name) {
					name, old, known = k, flags[k], true
				}
			}
		}
		if !known && len(flags) >= maxFlags {
			return errors.New("Höchstens 50 Merker")
		}
		if op == "+" || op == "-" {
			by, ok := parseQuantity(firstNonEmptyStr(value, "1"), i18n.EN)
			if !ok {
				return errors.New("Zum Zählen bitte eine Zahl angeben")
			}
			was, _ := parseQuantity(old.Value, i18n.EN)
			if op == "-" {
				by.raw = -by.raw
			}
			value = fmt.Sprint(math.Round((was.raw+by.raw)*1e6) / 1e6)
		}
		if known && old.Value == value {
			return nil
		}
		flags[name] = flag{Value: value, At: time.Now().Unix()}
		return nil
	})
	if err == nil {
		s.nudgeRules()
	}
	return value, err
}

// nudgeRules has the workflows looked at now instead of in the next round.
func (s *Server) nudgeRules() {
	select {
	case s.rules.nudge <- struct{}{}:
	default: // already asked for (or, in a test, nobody runs the rounds)
	}
}

// flagTile shows the flags to the editor as a tile with values.
func (s *Server) flagTile(user int64, lang string) (ruleTile, bool) {
	flags := s.flagsOf(user)
	if len(flags) == 0 {
		return ruleTile{}, false
	}
	t := ruleTile{ID: flagsTile, Name: i18n.T(lang, "Merker"), Group: i18n.T(lang, "eigene Werte"), Kind: "flags", Stats: []integrations.Stat{}, Actions: []integrations.Action{}}
	for name, f := range flags {
		t.Stats = append(t.Stats, integrations.Stat{Label: name, Value: f.Value})
	}
	slices.SortFunc(t.Stats, func(a, b integrations.Stat) int {
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
	})
	return t, true
}

func isFlags(name string) bool { return placeholderWord(name, "merker", "flags", "flag") }

// ---- values over time ----

const (
	minForecastSpan = 24 * time.Hour
	forecastBack    = 14 * 24 * time.Hour
)

// ruleRecords lists the values that workflows watch over time, by tile and
// German label: Heimdeck records them, also when the tile shows no chart.
func (s *Server) ruleRecords() map[int64][]string {
	out := map[int64][]string{}
	users, _ := s.store.Users()
	for _, u := range users {
		if u.Disabled {
			continue
		}
		for _, r := range s.rulesOf(u.ID) {
			for _, tr := range r.Triggers {
				if !r.On || tr.Kind != "trend" && tr.Kind != "forecast" || tr.Tile <= 0 {
					continue
				}
				if label := germanLabel(tr.Stat); !slices.Contains(out[tr.Tile], label) {
					out[tr.Tile] = append(out[tr.Tile], label)
				}
			}
		}
	}
	return out
}

// germanLabel is the label under which a value is recorded.
func germanLabel(label string) string { return i18n.Source(i18n.EN, label) }

// driftHolds: a value rises or falls by an amount within some time, or – a
// straight line through its last days – reaches a limit within some days. New
// points come every five minutes; in between the last answer counts.
func (s *Server) driftHolds(user int64, key, wfKey string, tr ruleTrigger, now time.Time, lang string) (bool, string, bool) {
	s.rules.mu.Lock()
	st := s.ruleState(key)
	if !st.driftAt.IsZero() && now.Sub(st.driftAt) < recordInterval && !now.Before(st.driftAt) {
		defer s.rules.mu.Unlock()
		return st.driftHolds, st.driftWhy, st.driftOK
	}
	s.rules.mu.Unlock()
	name, value, ok := s.valueOf(user, tr.Tile, tr.Stat, lang)
	holds, why := false, ""
	if ok {
		if tr.Kind == "trend" {
			holds, why, ok = s.trend(tr, value, now, lang)
		} else {
			holds, why, ok = s.forecast(tr, value, now, lang)
		}
		why = name + " · " + tr.Stat + ": " + why
	}
	s.rules.mu.Lock()
	defer s.rules.mu.Unlock()
	if value != "" {
		s.ruleState(wfKey).value = value
	}
	st.driftAt, st.driftHolds, st.driftWhy, st.driftOK = now, holds, why, ok
	return holds, why, ok
}

func (s *Server) recorded(tile int64, stat string, since time.Time) []store.Point {
	all, err := s.store.Points(tile, since)
	if err != nil {
		return nil
	}
	if pts := all[recSeries+germanLabel(stat)]; len(pts) > 0 {
		return pts
	}
	return all[recSeries+stat]
}

func (s *Server) trend(tr ruleTrigger, value string, now time.Time, lang string) (bool, string, bool) {
	cur, ok1 := parseQuantity(value, lang)
	by, ok2 := parseQuantity(tr.Value, lang)
	within := time.Duration(max(tr.Within, 5)) * time.Minute
	pts := s.recorded(tr.Tile, tr.Stat, now.Add(-within-recordInterval))
	if !ok1 || !ok2 || len(pts) == 0 || time.UnixMilli(pts[0].T).After(now.Add(-within+2*recordInterval)) {
		return false, "", false // not recorded long enough yet
	}
	was := pts[0].Value
	diff, amount := cur.v-was, math.Abs(by.raw)
	switch {
	case strings.Contains(tr.Value, "%") && !strings.Contains(value, "%"):
		amount = math.Abs(was) * amount / 100 // by a share of what it was
	case by.bytes && cur.bytes || by.unit != "" && by.unit == cur.unit:
		amount = math.Abs(by.v)
	default:
		amount *= cur.factor // a bare number is meant in the unit the tile shows
	}
	if tr.Op == "<" {
		diff = -diff
	}
	what := i18n.T(lang, "gestiegen um %s in %s")
	if tr.Op == "<" {
		what = i18n.T(lang, "gefallen um %s in %s")
	}
	shown := strings.Replace(roundVal(math.Abs(cur.v-was)/cur.factor), ".", decimalOf(lang), 1)
	return diff >= amount && amount > 0, value + ", " + fmt.Sprintf(what, shown, spanText(lang, tr.Within)), true
}

func decimalOf(lang string) string {
	if lang == i18n.DE {
		return ","
	}
	return "."
}

func spanText(lang string, minutes int) string {
	switch {
	case minutes%1440 == 0 && minutes > 0:
		return i18n.T(lang, "%d Tagen", minutes/1440)
	case minutes%60 == 0 && minutes > 0:
		return i18n.T(lang, "%d Std.", minutes/60)
	}
	return i18n.T(lang, "%d Min.", minutes)
}

// lineThrough is the straight line that fits points best: value = a + b·day.
func lineThrough(x, y []float64) (a, b float64) {
	n := float64(len(x))
	var sx, sy, sxx, sxy float64
	for i := range x {
		sx, sy, sxx, sxy = sx+x[i], sy+y[i], sxx+x[i]*x[i], sxy+x[i]*y[i]
	}
	d := n*sxx - sx*sx
	if d == 0 {
		return sy / n, 0
	}
	b = (n*sxy - sx*sy) / d
	return (sy - b*sx) / n, b
}

func (s *Server) forecast(tr ruleTrigger, value string, now time.Time, lang string) (bool, string, bool) {
	cur, ok1 := parseQuantity(value, lang)
	limit, ok2 := parseQuantity(tr.Value, lang)
	pts := s.recorded(tr.Tile, tr.Stat, now.Add(-forecastBack))
	if !ok1 || !ok2 || len(pts) < 12 || time.UnixMilli(pts[len(pts)-1].T).Sub(time.UnixMilli(pts[0].T)) < minForecastSpan {
		return false, "", false
	}
	want := limit.raw * cur.factor
	if limit.bytes && cur.bytes || limit.unit != "" && limit.unit == cur.unit {
		want = limit.v
	}
	past := cur.v >= want
	if tr.Op == "<" {
		past = cur.v <= want
	}
	if past {
		return true, value + ", " + i18n.T(lang, "%s ist schon erreicht", tr.Value), true
	}
	x, y := make([]float64, len(pts)), make([]float64, len(pts))
	for i, p := range pts {
		x[i], y[i] = float64(p.T-now.UnixMilli())/864e5, p.Value
	}
	_, slope := lineThrough(x, y)
	days := (want - cur.v) / slope // from where it is now, at the speed of the last days
	if slope == 0 || days < 0 || math.IsInf(days, 0) || math.IsNaN(days) || days > 3650 {
		return false, value, true
	}
	return days <= float64(max(tr.Within, 1)), value + ", " + i18n.T(lang, "%s in etwa %d Tagen", tr.Value, int(math.Ceil(days))), true
}

// ---- conditions ----

// moreCond are the conditions besides a value and a service that answers.
func (s *Server) moreCond(user int64, lang string, c ruleCond, now time.Time) (bool, string) {
	switch c.Kind {
	case "time":
		return ruleOnly{From: c.From, To: c.To, Days: c.Days}.ok(now), i18n.T(lang, "Es ist zwischen %s und %s", firstNonEmptyStr(c.From, "00:00"), firstNonEmptyStr(c.To, "24:00"))
	case "sun":
		desc := i18n.T(lang, "Es ist hell")
		if c.Event == "night" {
			desc = i18n.T(lang, "Es ist dunkel")
		}
		lat, lon, ok := s.sunPlace(user, c.Tile, lang)
		if !ok {
			return false, i18n.T(lang, "%s: Ort nicht gefunden", firstNonEmptyStr(c.Name, "?"))
		}
		rise, set, ok := integrations.SunTimes(lat, lon, now)
		day := now.After(rise) && now.Before(set)
		if !ok { // polar day or night
			day = (now.Month() > 3 && now.Month() < 10) == (lat > 0)
		}
		return day == (c.Event != "night"), desc
	}
	return false, ""
}

// condHolds says whether a condition holds in this run – also those about the
// run itself: how the last step went and what it brought.
func (w *wfRun) condHolds(c ruleCond) (bool, string) {
	switch c.Kind {
	case "failed":
		return w.lastFailed, i18n.T(w.lang, "Der letzte Schritt ist fehlgeschlagen")
	case "result":
		desc := i18n.T(w.lang, "Ergebnis") + " " + opWord(w.lang, c.Op) + " " + c.Value
		holds, ok := compareValue(w.result, c.Op, c.Value, w.lang)
		return ok && holds, desc
	}
	return w.s.condHolds(w.user, w.lang, c)
}
