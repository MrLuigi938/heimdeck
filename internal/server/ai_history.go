package server

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/heimdeck/heimdeck/internal/i18n"
	"github.com/heimdeck/heimdeck/internal/store"
)

// What Heimdeck recorded, for the AI: "was it like this before?" – the values
// of a tile day by day and when its service did not answer. Only what the tile
// records and shows (hourSeries), as on its charts.

const maxHistorySeries = 6

// tileSeries are the recorded values of a tile as hourly averages; a counter
// (an electricity meter) counts by how much it grew.
func (s *Server) tileSeries(t store.Tile, lang string, since, now time.Time) []namedPoints {
	names, err := s.store.SeriesNames(t.ID, since)
	if err != nil {
		return nil
	}
	var out []namedPoints
	for _, hs := range s.hourSeries(t, names, lang) {
		m, meter := meterSeries[hs.ID]
		p := namedPoints{id: hs.ID, label: hs.Label}
		if meter {
			p.unit = m.unit
		}
		if meter && m.counter {
			p.sum = true
			p.pts, err = s.store.HourlyGrowth(t.ID, hs.ID, since, now)
			for i := range p.pts {
				p.pts[i].Value /= m.factor
			}
		} else {
			p.pts, err = s.store.HourlyAverages(t.ID, hs.ID, since)
		}
		if err == nil && len(p.pts) > 0 {
			out = append(out, p)
		}
	}
	return out
}

type namedPoints struct {
	id, label, unit string
	sum             bool // a day is the sum of its hours, not their average
	pts             []store.Point
}

func roundVal(v float64) string {
	switch a := math.Abs(v); {
	case a >= 100 || v == math.Trunc(v):
		return strconv.FormatFloat(v, 'f', 0, 64)
	case a >= 1:
		return strconv.FormatFloat(v, 'f', 1, 64)
	}
	return strconv.FormatFloat(v, 'g', 2, 64)
}

// historyText describes the last days of a tile for the AI.
func (s *Server) historyText(t store.Tile, lang string, days int, now time.Time) string {
	days = min(max(days, 1), 90)
	since := now.AddDate(0, 0, -days)
	per := 1 // days per line
	if days > 21 {
		per = 7
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s, the last %d days (hourly averages; sizes in bytes, power in W, energy in Wh unless a unit is given):\n", clip(t.Name, 60), days)
	series := s.tileSeries(t, lang, since, now)
	for i, p := range series {
		if i == maxHistorySeries {
			fmt.Fprintf(&b, "… %d more values\n", len(series)-i)
			break
		}
		fmt.Fprintf(&b, "## %s\n", strings.TrimSpace(p.label+" "+p.unit))
		type span struct {
			from          time.Time
			low, high, to float64
			n             int
		}
		var spans []*span
		for _, pt := range p.pts {
			at := time.UnixMilli(pt.T).In(now.Location())
			day := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, at.Location())
			if len(spans) == 0 || !day.Before(spans[len(spans)-1].from.AddDate(0, 0, per)) {
				spans = append(spans, &span{from: day, low: pt.Value, high: pt.Value})
			}
			sp := spans[len(spans)-1]
			sp.low, sp.high, sp.to, sp.n = min(sp.low, pt.Value), max(sp.high, pt.Value), sp.to+pt.Value, sp.n+1
		}
		for _, sp := range spans {
			when := sp.from.Format("Mon 2006-01-02")
			if per > 1 {
				when = "week from " + sp.from.Format("2006-01-02")
			}
			if p.sum {
				fmt.Fprintf(&b, "- %s: total %s, most in an hour %s\n", when, roundVal(sp.to), roundVal(sp.high))
			} else {
				fmt.Fprintf(&b, "- %s: average %s, lowest %s, highest %s\n", when, roundVal(sp.to/float64(sp.n)), roundVal(sp.low), roundVal(sp.high))
			}
		}
	}
	if len(series) == 0 {
		b.WriteString("No values are recorded for this tile (the user can switch recording on in the tile's settings, under the values it shows).\n")
	}
	// Outages by day.
	buckets, _ := s.store.CheckBuckets(since, time.Hour)
	seen := false
	for _, kind := range []string{"int", "ext"} {
		var bad []string
		total, up := 0, 0
		for _, bk := range buckets {
			if bk.TileID != t.ID || bk.Kind != kind {
				continue
			}
			total, up = total+bk.Total, up+bk.Up
			if bk.Up < bk.Total {
				bad = append(bad, fmt.Sprintf("%s (%d of %d checks failed)", time.Unix(bk.Start, 0).In(now.Location()).Format("Mon 2006-01-02 15:00"), bk.Total-bk.Up, bk.Total))
			}
		}
		if total == 0 {
			continue
		}
		seen = true
		what := "Service"
		if kind == "ext" {
			what = "Public address"
		}
		fmt.Fprintf(&b, "%s reachable in %.2f %% of the checks", what, 100*float64(up)/float64(total))
		if len(bad) > 0 {
			more := ""
			if len(bad) > 12 {
				more = fmt.Sprintf(" and in %d hours before", len(bad)-12)
				bad = bad[len(bad)-12:]
			}
			b.WriteString("; not in the hour from " + strings.Join(bad, ", ") + more)
		}
		b.WriteString("\n")
	}
	if !seen {
		b.WriteString("Heimdeck keeps the reachability checks of the last days only; there are none for this tile.\n")
	}
	return b.String()
}

// weekValues compares the recorded values of the last seven days with the
// seven before, for the review of the week.
func (s *Server) weekValues(tiles []store.Tile, lang string, now time.Time) string {
	var b strings.Builder
	week := now.AddDate(0, 0, -7)
	lines := 0
	for _, t := range tiles {
		if t.ID <= 0 {
			continue
		}
		for _, p := range s.tileSeries(t, lang, now.AddDate(0, 0, -14), now) {
			var sum, before, low, high float64
			var n, m int
			for _, pt := range p.pts {
				if pt.T < week.UnixMilli() {
					before, m = before+pt.Value, m+1
					continue
				}
				if n == 0 {
					low, high = pt.Value, pt.Value
				}
				low, high = min(low, pt.Value), max(high, pt.Value)
				sum, n = sum+pt.Value, n+1
			}
			if n == 0 || lines >= 40 {
				continue
			}
			lines++
			name := strings.TrimSpace(clip(t.Name, 60) + " · " + p.label + " " + p.unit)
			if p.sum {
				fmt.Fprintf(&b, "- %s: total %s", name, roundVal(sum))
				if m > 100 {
					b.WriteString(", the week before " + roundVal(before))
				}
			} else {
				fmt.Fprintf(&b, "- %s: average %s (lowest %s, highest %s)", name, roundVal(sum/float64(n)), roundVal(low), roundVal(high))
				if m > 0 {
					b.WriteString(", the week before " + roundVal(before/float64(m)))
				}
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func (tr *toolRun) history(name, days string) string {
	found := tr.find(name)
	if len(found) == 0 {
		return "No tile called \"" + clip(name, 60) + "\" on the dashboard. Use list_tiles to see the names."
	}
	n, err := strconv.Atoi(strings.TrimSpace(days))
	if err != nil || n < 1 {
		n = 7
	}
	var b strings.Builder
	for i, t := range found {
		if i == 2 {
			break
		}
		if t.ID <= 0 {
			b.WriteString(i18n.T(tr.lang, "Wetter") + ": no history is kept.\n")
			continue
		}
		b.WriteString(tr.s.historyText(t, tr.lang, n, time.Now()))
	}
	return b.String()
}
