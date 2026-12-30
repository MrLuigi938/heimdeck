package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/heimdeck/heimdeck/internal/secret"
)

// SQLite gives the number of a deleted tile to the next one: it must not get
// the old one's values (they may be another person's).
func TestDeletedTileLeavesNoValues(t *testing.T) {
	dir := t.TempDir()
	box, err := secret.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(filepath.Join(dir, "t.db"), box)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for name, remove := range map[string]func(Tile, Group) error{
		"tile":  func(t Tile, _ Group) error { return s.DeleteTile(t.ID) },
		"group": func(_ Tile, g Group) error { return s.DeleteGroup(g.ID) },
	} {
		g, err := s.CreateGroup("A", 0)
		if err != nil {
			t.Fatal(err)
		}
		tile := Tile{GroupID: g.ID, Name: "Zähler", Integration: "link"}
		if err := s.SaveTile(&tile); err != nil {
			t.Fatal(err)
		}
		s.AddPoints(tile.ID, []Point{{Name: "x", T: time.Now().UnixMilli(), Value: 1}})
		if err := remove(tile, g); err != nil {
			t.Fatal(err)
		}
		if pts, _ := s.LatestPoints(tile.ID); len(pts) != 0 {
			t.Errorf("%s: values left: %v", name, pts)
		}
	}
}
