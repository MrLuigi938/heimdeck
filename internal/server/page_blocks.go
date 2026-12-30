package server

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/heimdeck/heimdeck/internal/store"
)

// The info blocks of a freely arranged page (clock, weather, notes …) live in
// the user's page layout, not among the tiles. Those that hold something of
// their own – the weather for a place, a note, a countdown – belong to what
// the dashboard shows just as much, so everything that reads the dashboard
// (AI chat, tools, the reports in Telegram, workflows) gets them from here.
// Blocks that only show a tile's data are covered by that tile.

// pageBlock is one block as stored in the setting pageLayout.
type pageBlock struct {
	Type string         `json:"type"`
	Tile int64          `json:"tile"`
	Opt  map[string]any `json:"opt"`
}

func (b pageBlock) text(key string) string {
	v, _ := b.Opt[key].(string)
	return strings.TrimSpace(v)
}

// pageBlocks are the blocks on the pages the user really sees: the layout of
// each of their dashboards, or the one for all. The order is stable.
func (s *Server) pageBlocks(user int64) []pageBlock {
	type layout struct {
		Mode   string               `json:"mode"`
		Blocks map[string]pageBlock `json:"blocks"`
	}
	var all struct {
		All    *layout            `json:"all"`
		Boards map[string]*layout `json:"boards"`
	}
	raw := s.settingsFor(user)["pageLayout"]
	if raw == "" || json.Unmarshal([]byte(raw), &all) != nil {
		return s.sharedBlocks(user)
	}
	boards, err := s.store.Boards()
	if err != nil {
		return nil
	}
	var out []pageBlock
	usedAll := false
	for _, b := range boards {
		if b.OwnerID != user {
			continue
		}
		l := all.Boards[strconv.FormatInt(b.ID, 10)]
		if l == nil {
			if usedAll {
				continue
			}
			l, usedAll = all.All, true
		}
		if l == nil || l.Mode != "free" {
			continue
		}
		ids := make([]string, 0, len(l.Blocks))
		for id := range l.Blocks {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			out = append(out, l.Blocks[id])
		}
	}
	return append(out, s.sharedBlocks(user)...)
}

// sharedBlocks are the blocks on dashboards others share with the user, as far
// as they show something of their own (no tile).
func (s *Server) sharedBlocks(user int64) []pageBlock {
	shares, err := s.store.SharesFor(user)
	if err != nil {
		return nil
	}
	var out []pageBlock
	for _, sh := range shares {
		if !sh.Accepted {
			continue
		}
		blocks, _ := s.sharedLayout(sh, func(int64) bool { return false })["blocks"].(map[string]any)
		for _, id := range slices.Sorted(maps.Keys(blocks)) {
			b, _ := json.Marshal(blocks[id])
			var one pageBlock
			if json.Unmarshal(b, &one) == nil {
				out = append(out, one)
			}
		}
	}
	return out
}

// weatherTile is the weather for a place as a tile that is not stored: the
// weather block and everything that reads it share one way to the data (and
// its cache). The negative ID never meets a real tile.
func weatherTile(place, units string) store.Tile {
	if units != "°F" {
		units = "°C"
	}
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(place) + "|" + units))
	// The whole week: the block shows as many days as it has room for.
	return store.Tile{ID: -int64(h.Sum32()) - 1, Name: place, Integration: "weather", ShowWidget: true,
		Config: map[string]string{"place": place, "days": "7", "units": units}}
}

// blockTiles are the weather blocks with a place of their own, each place
// once and not when a tile in have already shows it.
func (s *Server) blockTiles(user int64, have []store.Tile) []store.Tile {
	seen := map[string]bool{}
	for _, t := range have {
		if t.Integration == "weather" {
			seen[strings.ToLower(strings.TrimSpace(t.Config["place"]))] = true
		}
	}
	var out []store.Tile
	for _, b := range s.pageBlocks(user) {
		place := b.text("place")
		if b.Type != "weather" || place == "" || seen[strings.ToLower(place)] {
			continue
		}
		seen[strings.ToLower(place)] = true
		out = append(out, weatherTile(place, b.text("units")))
	}
	return out
}

// blockNotes are the notes and countdowns on the user's pages, as lines for the AI.
func (s *Server) blockNotes(user int64, now time.Time) []string {
	var out []string
	add := func(line string) {
		if !slices.Contains(out, line) && len(out) < 12 {
			out = append(out, line)
		}
	}
	for _, b := range s.pageBlocks(user) {
		switch b.Type {
		case "text":
			if text := strings.Join(strings.Fields(b.text("text")), " "); text != "" {
				add("- note: " + clip(text, 400))
			}
		case "countdown":
			yearly, _ := b.Opt["yearly"].(bool)
			if line := countdownLine(b.text("label"), b.text("date"), yearly, now); line != "" {
				add(line)
			}
		}
	}
	return out
}

// countdownLine says how many days are left; "" without a valid date or when
// it is long over. A yearly date (a birthday) means its next return.
func countdownLine(label, date string, yearly bool, now time.Time) string {
	d, err := time.ParseInLocation("2006-01-02", date, time.UTC)
	if err != nil {
		return ""
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if yearly {
		d = time.Date(today.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		if d.Before(today) {
			d = d.AddDate(1, 0, 0)
		}
	}
	days := int(d.Sub(today).Hours() / 24)
	if days < 0 {
		return ""
	}
	if label == "" {
		label = "date"
	}
	when := fmt.Sprintf("in %d days", days)
	switch days {
	case 0:
		when = "TODAY"
	case 1:
		when = "tomorrow"
	}
	return "- countdown: " + clip(label, 80) + " – " + when + " (" + d.Format("2006-01-02") + ")"
}
