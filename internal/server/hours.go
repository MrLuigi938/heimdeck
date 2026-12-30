package server

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/integrations"
	"github.com/heimdeck/heimdeck/internal/store"
)

// The meter series of an electricity meter tile, with a name to show. Import
// and export are counters: they count by how much they grew.
var meterSeries = map[string]struct {
	label, unit string
	factor      float64
	counter     bool
}{
	"meter:import": {"Bezug", "kWh", 1000, true},
	"meter:export": {"Einspeisung", "kWh", 1000, true},
	"meter:power":  {"Leistung", "W", 1, false},
}

type hourSeries struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// handleTileHours returns the hourly averages of a value a tile has recorded –
// for the heatmap block. The page sorts them into weekdays and hours itself,
// it knows the time zone of whoever is looking. Only what the tile records
// (and, of a data source, shows) can be asked for.
func (s *Server) handleTileHours(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	t, _, code, err := s.tileAccess(r, id)
	if err != nil {
		writeErr(w, code, err)
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days < 1 || days > 90 {
		days = 28
	}
	now := time.Now()
	since := now.AddDate(0, 0, -days)
	names, err := s.store.SeriesNames(t.ID, since)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	lang := langOf(r)
	list := s.hourSeries(t, names, lang)
	out := map[string]any{"series": list, "hours": [][2]float64{}}
	name := r.URL.Query().Get("series")
	i := slices.IndexFunc(list, func(x hourSeries) bool { return x.ID == name })
	if i < 0 {
		i = 0 // the one chosen is no longer recorded: the first there is
	}
	if len(list) == 0 {
		writeJSON(w, out)
		return
	}
	name = list[i].ID
	unit, bytes, factor := "", false, 1.0
	m, meter := meterSeries[name]
	var pts []store.Point
	if meter && m.counter {
		pts, err = s.store.HourlyGrowth(t.ID, name, since, now)
	} else {
		pts, err = s.store.HourlyAverages(t.ID, name, since)
	}
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	if meter {
		unit, factor = m.unit, m.factor
	} else if data, pending, err := s.widget(t, lang, 3*time.Second); err == nil && !pending {
		unit, bytes, factor = shownUnit(data, list[i].Label, strings.TrimPrefix(name, recSeries), lang)
	}
	hours := make([][2]float64, len(pts))
	for j, p := range pts {
		hours[j] = [2]float64{float64(p.T), p.Value / factor}
	}
	out["id"], out["label"], out["unit"], out["bytes"], out["hours"] = name, list[i].Label, unit, bytes, hours
	writeJSON(w, out)
}

// hourSeries names the series of a tile that may be shown.
func (s *Server) hourSeries(t store.Tile, names []string, lang string) []hourSeries {
	recorded := recordedKeys(t)
	var only []string // a data source can be limited to some of its values
	if t.Integration == "datasource" {
		for _, n := range strings.Split(s.instance(t, lang).V("names"), ",") {
			if n = strings.TrimSpace(n); n != "" {
				only = append(only, n)
			}
		}
	}
	out := []hourSeries{}
	for _, n := range names {
		if k, ok := strings.CutPrefix(n, recSeries); ok {
			if slices.Contains(recorded, k) {
				out = append(out, hourSeries{n, i18n.T(lang, k)})
			}
		} else if m, ok := meterSeries[n]; ok && t.Integration == "smartmeter" {
			out = append(out, hourSeries{n, i18n.T(lang, m.label)})
		} else if t.Integration == "datasource" && (len(only) == 0 || slices.Contains(only, n)) {
			out = append(out, hourSeries{n, n})
		}
	}
	return out
}

// shownUnit is the unit a value has on its tile right now, and by what to
// divide the stored one for it (power and energy are stored in W and Wh).
func shownUnit(w *integrations.Widget, label, key, lang string) (unit string, bytes bool, factor float64) {
	factor = 1
	if w == nil {
		return
	}
	for _, st := range w.Stats {
		if st.Label != label && st.Label != key {
			continue
		}
		if q, ok := parseQuantity(st.Value, lang); ok && q.bytes {
			bytes = true
		} else if m := numUnitRe.FindStringSubmatch(st.Value); m != nil {
			unit = strings.TrimSpace(m[2])
			if q.unit != "" {
				factor = q.factor
			}
		}
	}
	return
}
