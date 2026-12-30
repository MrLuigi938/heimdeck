package server

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/heimdeck/heimdeck/internal/store"
)

// The heatmap's hourly values: averages of what a tile records, growth of a
// meter – and nothing of a value that is not recorded or not shown.
func TestTileHours(t *testing.T) {
	app, base := auditServer(t)
	luis := newTestClient(t, base)
	luis.call("POST", "/api/setup", map[string]string{"username": "luis", "password": "admin-pw-123", "language": "de"})
	boards, _ := app.store.Boards()
	group, err := app.store.CreateGroup("Test", boards[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	add := func(kind string, cfg map[string]string, hide ...string) int64 {
		tile := store.Tile{GroupID: group.ID, Name: kind, Integration: kind, Config: cfg, Hide: hide, ShowWidget: true}
		if err := app.store.SaveTile(&tile); err != nil {
			t.Fatal(err)
		}
		return tile.ID
	}
	source := add("datasource", map[string]string{"names": "temp"})
	meter := add("smartmeter", nil)
	hour := time.Now().Truncate(time.Hour).Add(-5 * time.Hour)
	at := func(m int) int64 { return hour.Add(time.Duration(m) * time.Minute).UnixMilli() }
	app.store.AddPoints(source, []store.Point{{Name: "temp", T: at(1), Value: 20}, {Name: "temp", T: at(30), Value: 22}, {Name: "temp", T: at(61), Value: 30},
		{Name: "geheim", T: at(1), Value: 1}, {Name: recSeries + "alt", T: at(1), Value: 1}})
	app.store.AddPoints(meter, []store.Point{{Name: "meter:import", T: at(0), Value: 1000}, {Name: "meter:import", T: at(30), Value: 1500}, {Name: "meter:import", T: at(60), Value: 2000}, {Name: "meter:import", T: at(90), Value: 0}})

	get := func(id int64, query string) (out struct {
		Series []hourSeries
		Label  string
		Unit   string
		Hours  [][2]float64
	}) {
		code, body := luis.call("GET", fmt.Sprintf("/api/tiles/%d/hours?%s", id, query), nil)
		if code != 200 {
			t.Fatalf("hours: %d %v", code, body)
		}
		b, _ := json.Marshal(body)
		json.Unmarshal(b, &out)
		return
	}
	got := get(source, "series=geheim")
	if len(got.Series) != 1 || got.Series[0].ID != "temp" || got.Label != "temp" {
		t.Fatalf("series: %+v", got)
	}
	if len(got.Hours) != 2 || got.Hours[0][1] != 21 || got.Hours[1][1] != 30 || int64(got.Hours[0][0]) != hour.UnixMilli() {
		t.Fatalf("averages: %v", got.Hours)
	}
	got = get(meter, "")
	if got.Unit != "kWh" || len(got.Hours) != 1 || got.Hours[0][1] != 1 {
		t.Fatalf("meter: %+v", got)
	}
	if code, _ := newTestClient(t, base).call("GET", fmt.Sprintf("/api/tiles/%d/hours", source), nil); code != 401 {
		t.Fatalf("without signing in: %d", code)
	}
}
