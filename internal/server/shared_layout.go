package server

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/heimdeck/heimdeck/internal/store"
)

// A shared dashboard comes with its owner's free arrangement and info blocks.
// The owner can keep parts of it from each person: whole groups ("g12") and
// blocks ("i1a"). What is hidden never leaves the server – a hidden group's
// tiles cannot be read, searched or asked about either (groupsFor).

var hiddenAreaRe = regexp.MustCompile(`^(g[0-9]{1,18}|i[a-z0-9]{1,16})$`)

// hiddenAreas checks what a share should hide; ok is false for anything else.
func hiddenAreas(list []string) (out []string, ok bool) {
	if len(list) > 300 {
		return nil, false
	}
	for _, a := range list {
		if !hiddenAreaRe.MatchString(a) {
			return nil, false
		}
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out, true
}

func groupArea(id int64) string { return "g" + strconv.FormatInt(id, 10) }

// visibleAlbums leaves the albums of tiles the other person cannot see out of
// a list of pictures.
func visibleAlbums(list string, tileOK func(int64) bool) string {
	lines := strings.Split(list, "\n")
	return strings.Join(slices.DeleteFunc(lines, func(l string) bool {
		m := albumRe.FindStringSubmatch(l)
		if m == nil {
			return false
		}
		id, _ := strconv.ParseInt(m[1], 10, 64)
		return !tileOK(id)
	}), "\n")
}

// sharedLayout is the owner's arrangement of a dashboard for a person it is
// shared with, or nil when the owner has not arranged it freely. tileOK says
// which tiles that person can see; blocks showing any other tile stay out.
func (s *Server) sharedLayout(sh store.Share, tileOK func(int64) bool) map[string]any {
	var all struct {
		All    map[string]any            `json:"all"`
		Boards map[string]map[string]any `json:"boards"`
	}
	raw := s.settingsFor(sh.OwnerID)["pageLayout"]
	if raw == "" || json.Unmarshal([]byte(raw), &all) != nil {
		return nil
	}
	l := all.Boards[strconv.FormatInt(sh.BoardID, 10)]
	if l == nil {
		l = all.All
	}
	if l == nil || l["mode"] != "free" {
		return nil
	}
	out := map[string]any{"mode": "free"}
	if l["settingsApart"] == true {
		out["settingsApart"] = true
	}
	// The way to the other dashboards and the settings is always there: the
	// owner may have hidden it for themselves.
	parts := []string{}
	if hidden, ok := l["hidden"].([]any); ok {
		for _, h := range hidden {
			if p, _ := h.(string); p != "" && p != "boards" && p != "tools" {
				parts = append(parts, p)
			}
		}
	}
	out["hidden"] = parts

	blocks := map[string]any{}
	gone := map[string]bool{}
	list, _ := l["blocks"].(map[string]any)
	for id, b := range list {
		block, _ := b.(map[string]any)
		if block == nil || slices.Contains(sh.Hidden, id) || !shareBlock(block, tileOK) {
			gone[id] = true
			continue
		}
		blocks[id] = block
	}
	out["blocks"] = blocks
	for _, size := range []string{"desktop", "tablet"} {
		places, ok := l[size].(map[string]any)
		if !ok {
			continue
		}
		for id := range places {
			if gone[id] || slices.Contains(sh.Hidden, id) {
				delete(places, id)
			}
		}
		out[size] = places
	}
	return out
}

// shareBlock prepares a block for the other person and says whether it can be shown.
func shareBlock(block map[string]any, tileOK func(int64) bool) bool {
	opt, _ := block["opt"].(map[string]any)
	if pictures, ok := opt["pictures"].(string); ok {
		opt["pictures"] = visibleAlbums(pictures, tileOK)
	}
	tile, _ := block["tile"].(float64)
	if tile == 0 {
		return true
	}
	if place, _ := opt["place"].(string); block["type"] == "weather" && strings.TrimSpace(place) != "" {
		delete(block, "tile") // it shows the place, not the tile
		return true
	}
	return tileOK(int64(tile))
}
