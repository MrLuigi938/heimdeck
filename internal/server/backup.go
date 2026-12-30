package server

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"regexp"
	"strconv"

	"github.com/heimdeck/heimdeck/internal/store"
)

type exportTile struct {
	ID          int64             `json:"id,omitempty"` // the number in blocks and photo albums
	Name        string            `json:"name"`
	URL         string            `json:"url"`
	ExternalURL string            `json:"externalUrl,omitempty"`
	APIURL      string            `json:"apiUrl,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	Description string            `json:"description,omitempty"`
	Integration string            `json:"integration"`
	Config      map[string]string `json:"config,omitempty"`
	Insecure    bool              `json:"insecure,omitempty"`
	ShowWidget  bool              `json:"showWidget"`
	NoMonitor   bool              `json:"noMonitor,omitempty"`
	MonitorExt  bool              `json:"monitorExternal,omitempty"`
	Grid        *store.GridPos    `json:"grid,omitempty"`
	Hide        []string          `json:"hide,omitempty"`
	AppAndroid  string            `json:"appAndroid,omitempty"`
	AppIOS      string            `json:"appIos,omitempty"`
}

type exportData struct {
	Version  int               `json:"version"`
	Settings map[string]string `json:"settings"`
	// The dashboards themselves, also those without groups. Older backups only
	// have their names, with the groups.
	Boards []exportBoard `json:"boards,omitempty"`
	Groups []exportGroup `json:"groups"`
	Memory []string      `json:"memory,omitempty"` // what the AI remembers
	// Workflows by the names of their tiles (they get new numbers on restore).
	Workflows []rule `json:"workflows,omitempty"`
}

type exportBoard struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Icon       string `json:"icon,omitempty"`
	Background string `json:"background,omitempty"`
	Theme      string `json:"theme,omitempty"`
}

type exportGroup struct {
	ID         int64        `json:"id,omitempty"` // the number in the page layout
	Board      string       `json:"board,omitempty"`
	Layout     string       `json:"layout,omitempty"`
	Arrange    string       `json:"arrange,omitempty"`
	Name       string       `json:"name"`
	Visibility string       `json:"visibility,omitempty"`
	Tiles      []exportTile `json:"tiles"`
}

// handleExport writes groups, tiles and settings. API keys are left out on purpose.
// Only the user's own dashboards are in it, and the instance settings only for an admin.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	settings := publicSettings(s.settingsFor(uid(r)))
	if !s.isAdmin(r) {
		for k := range instanceSettings {
			delete(settings, k)
		}
	}
	delete(settings, settingsMoved)
	groups, err := s.store.Groups()
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	tiles, _ := s.store.Tiles()
	locked, _ := s.lockedGroups(r)
	boards, _ := s.store.BoardsOf(uid(r))
	boardNames := map[int64]string{}
	for _, b := range boards {
		boardNames[b.ID] = b.Name
	}
	data := exportData{Version: 1, Settings: settings}
	for _, b := range boards {
		data.Boards = append(data.Boards, exportBoard{ID: b.ID, Name: b.Name, Icon: b.Icon, Background: b.Background, Theme: b.Theme})
	}
	for _, m := range s.memoryOf(uid(r)) {
		data.Memory = append(data.Memory, m.Text)
	}
	for _, g := range groups {
		// Locked groups stay out of the backup; protected ones are restored as hidden (no passwords in backups).
		if _, own := boardNames[g.BoardID]; !own || locked[g.ID] {
			continue
		}
		eg := exportGroup{ID: g.ID, Name: g.Name, Board: boardNames[g.BoardID], Layout: g.Layout, Arrange: g.Arrange, Tiles: []exportTile{}}
		if g.Visibility != store.Visible {
			eg.Visibility = store.Hidden
		}
		for _, t := range tiles {
			if t.GroupID == g.ID {
				eg.Tiles = append(eg.Tiles, exportTile{ID: t.ID, Name: t.Name, URL: t.URL, ExternalURL: t.ExternalURL, APIURL: t.APIURL, Icon: t.Icon,
					Description: t.Description, Integration: t.Integration, Config: withoutHookKey(t.Config), Insecure: t.Insecure, ShowWidget: t.ShowWidget, NoMonitor: !t.Monitor, MonitorExt: t.MonitorExt, Grid: t.Grid, Hide: t.Hide, AppAndroid: t.AppAndroid, AppIOS: t.AppIOS})
			}
		}
		data.Groups = append(data.Groups, eg)
	}
	data.Workflows = s.exportRules(uid(r))
	w.Header().Set("Content-Disposition", `attachment; filename="heimdeck-backup.json"`)
	writeJSON(w, data)
}

// handleImport adds the groups and tiles of a backup to the dashboard.
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, 5<<20))
	if err != nil {
		writeErr(w, 400, errors.New("ungültige Anfrage"))
		return
	}
	if isHeimdallExport(body) {
		s.importHeimdall(w, r, body)
		return
	}
	var data exportData
	if err := json.Unmarshal(body, &data); err != nil || data.Version != 1 {
		writeErr(w, 400, errors.New("keine gültige Heimdeck-Sicherung oder Heimdall-Export"))
		return
	}
	me := uid(r)
	admin := s.isAdmin(r)
	// These name dashboards, groups and tiles by number, and all of them get new
	// ones: they follow at the end.
	numbered := map[string]string{}
	for _, k := range []string{"pageLayout", "pageWidthBoards", "background"} {
		if v, ok := data.Settings[k]; ok && len(data.Boards) > 0 {
			numbered[k] = v
			delete(data.Settings, k)
		}
	}
	if len(data.Settings) > 0 {
		for k := range data.Settings {
			if !allowedSettings[k] || (instanceSettings[k] && !admin) {
				delete(data.Settings, k)
			}
		}
		// Addresses that do not check out are left out, the rest is restored.
		if checkSettings(data.Settings) != nil {
			for k, v := range data.Settings {
				one := map[string]string{k: v}
				if k == "searchEngine" {
					one["searchUrl"] = data.Settings["searchUrl"]
				}
				if checkSettings(one) != nil {
					delete(data.Settings, k)
				}
			}
			logErr("import settings", checkSettings(data.Settings))
		}
		logErr("import settings", s.saveSettings(me, admin, data.Settings))
	}
	count := 0
	boards, _ := s.store.BoardsOf(me)
	boardIDs := map[string]int64{}
	for _, b := range boards {
		boardIDs[b.Name] = b.ID
	}
	first, err := s.firstBoard(me)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	nums := newNumbers{board: map[int64]int64{}, group: map[int64]int64{}, tile: map[int64]int64{}}
	var skipped []string
	restored := map[int64]exportBoard{}
	for _, eb := range data.Boards {
		id := boardIDs[eb.Name]
		if id == 0 {
			b := store.Board{OwnerID: me, Name: eb.Name}
			if err := s.store.SaveBoard(&b); err != nil {
				logErr("import board", err)
				continue
			}
			id = b.ID
			boardIDs[eb.Name] = id
		}
		nums.board[eb.ID] = id
		restored[id] = eb
	}
	for _, eg := range data.Groups {
		boardID := boardIDs[eg.Board]
		if boardID == 0 && eg.Board == "" {
			boardID = first
		}
		if eg.Board != "" && boardID == 0 {
			b := store.Board{OwnerID: me, Name: eg.Board}
			if err := s.store.SaveBoard(&b); err == nil {
				boardID = b.ID
				boardIDs[eg.Board] = b.ID
			}
		}
		g, err := s.store.CreateGroup(eg.Name, boardID)
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		nums.group[eg.ID] = g.ID
		// Older backups may say "columns"; that arrangement no longer exists and becomes rows.
		if eg.Visibility == store.Hidden || tileLayouts[eg.Layout] || eg.Arrange == "free" {
			if eg.Visibility == store.Hidden {
				g.Visibility = store.Hidden
			}
			if tileLayouts[eg.Layout] {
				g.Layout = eg.Layout
			}
			if eg.Arrange == "free" {
				g.Arrange = "free"
			}
			logErr("import group", s.store.UpdateGroup(g))
		}
		for _, et := range eg.Tiles {
			monitor := !et.NoMonitor
			if et.Config["hookKey"] == freshKey {
				et.Config["hookKey"] = rand.Text()
			}
			t, err := s.buildTile(tileInput{Tile: store.Tile{
				GroupID: g.ID, Name: et.Name, URL: et.URL, ExternalURL: et.ExternalURL, APIURL: et.APIURL, Icon: et.Icon, Description: et.Description,
				Integration: et.Integration, Config: et.Config, Insecure: et.Insecure, ShowWidget: et.ShowWidget, Grid: et.Grid, Hide: et.Hide,
				MonitorExt: et.MonitorExt, AppAndroid: et.AppAndroid, AppIOS: et.AppIOS,
			}, Monitor: &monitor}, me)
			if err == nil {
				err = s.store.SaveTile(&t)
			}
			if err != nil {
				skipped = append(skipped, et.Name)
				continue
			}
			nums.tile[et.ID] = t.ID
			count++
		}
	}
	// Now that all numbers are known: look and arrangement of the dashboards.
	for id, eb := range restored {
		b, err := s.store.Board(id)
		if err != nil {
			continue
		}
		b.Icon, b.Background, b.Theme = eb.Icon, nums.albums(eb.Background), eb.Theme
		logErr("import board", s.store.SaveBoard(&b))
	}
	for k, v := range numbered {
		switch k {
		case "pageLayout":
			v = nums.layout(v)
		case "pageWidthBoards":
			v = nums.widths(v)
		case "background":
			v = nums.albums(v)
		}
		one := map[string]string{k: v}
		if err := checkSettings(one); err != nil {
			logErr("import settings", err)
			continue
		}
		logErr("import settings", s.saveSettings(me, admin, one))
	}
	for _, m := range data.Memory {
		if _, err := s.addMemory(me, m, langOf(r)); err != nil {
			break // full
		}
	}
	// Workflows after the tiles, so they find them by name.
	workflows := s.importRules(r, data.Workflows)
	slog.Debug("Sicherung importiert", "gruppen", len(data.Groups), "kacheln", count, "workflows", workflows)
	writeJSON(w, map[string]any{"ok": true, "tiles": count, "workflows": workflows, "skipped": skipped})
}

// freshKey stands in a backup where a key was.
const freshKey = "new"

// withoutHookKey: the address a webhook tile listens at is a key too, and two
// tiles with the same one would take each other's messages. A restored tile
// gets a new one.
func withoutHookKey(config map[string]string) map[string]string {
	if config["hookKey"] == "" {
		return config
	}
	out := maps.Clone(config)
	out["hookKey"] = freshKey
	return out
}

// newNumbers says which number a dashboard, group or tile of a backup got here.
type newNumbers struct{ board, group, tile map[int64]int64 }

var albumRe = regexp.MustCompile(`album:(\d+):`)

// albums puts the new tile numbers into a list of backgrounds or pictures.
func (n newNumbers) albums(v string) string {
	return albumRe.ReplaceAllStringFunc(v, func(m string) string {
		old, _ := strconv.ParseInt(albumRe.FindStringSubmatch(m)[1], 10, 64)
		return "album:" + strconv.FormatInt(n.tile[old], 10) + ":" // 0 = no longer there
	})
}

func (n newNumbers) widths(v string) string {
	var per map[string]string
	if json.Unmarshal([]byte(v), &per) != nil {
		return ""
	}
	out := map[string]string{}
	for k, w := range per {
		old, _ := strconv.ParseInt(k, 10, 64)
		if id := n.board[old]; id != 0 {
			out[strconv.FormatInt(id, 10)] = w
		}
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// layout puts the new numbers into a page layout: the dashboards it is for,
// the places of the groups ("g12") and the tiles its blocks show.
func (n newNumbers) layout(v string) string {
	var all map[string]any
	if json.Unmarshal([]byte(v), &all) != nil {
		return ""
	}
	one := func(l any) {
		m, _ := l.(map[string]any)
		for _, size := range []string{"desktop", "tablet"} {
			places, ok := m[size].(map[string]any)
			if !ok {
				continue
			}
			out := map[string]any{}
			for key, place := range places {
				if len(key) > 1 && key[0] == 'g' {
					if old, err := strconv.ParseInt(key[1:], 10, 64); err == nil {
						id := n.group[old]
						if id == 0 {
							continue
						}
						key = "g" + strconv.FormatInt(id, 10)
					}
				}
				out[key] = place
			}
			m[size] = out
		}
		blocks, _ := m["blocks"].(map[string]any)
		for _, b := range blocks {
			block, _ := b.(map[string]any)
			if old, ok := block["tile"].(float64); ok && old != 0 {
				block["tile"] = n.tile[int64(old)]
			}
			if opt, _ := block["opt"].(map[string]any); opt != nil {
				if p, ok := opt["pictures"].(string); ok {
					opt["pictures"] = n.albums(p)
				}
			}
		}
	}
	one(all["all"])
	if boards, ok := all["boards"].(map[string]any); ok {
		out := map[string]any{}
		for key, l := range boards {
			old, _ := strconv.ParseInt(key, 10, 64)
			if id := n.board[old]; id != 0 {
				one(l)
				out[strconv.FormatInt(id, 10)] = l
			}
		}
		all["boards"] = out
	}
	b, _ := json.Marshal(all)
	return string(b)
}
