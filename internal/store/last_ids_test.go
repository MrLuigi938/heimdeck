package store

import (
	"path/filepath"
	"testing"

	"github.com/heimdeck/heimdeck/internal/secret"
)

// The number of a deleted dashboard must not come back: layouts, workflows
// and events that still name it would then belong to the new one.
func TestNumbersAreNotReused(t *testing.T) {
	dir := t.TempDir()
	box, _ := secret.Open(dir)
	st, err := Open(filepath.Join(dir, "t.db"), box)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	add := func() int64 {
		b := Board{OwnerID: 1, Name: "x"}
		if err := st.SaveBoard(&b); err != nil {
			t.Fatal(err)
		}
		return b.ID
	}
	add()
	last := add()
	if err := st.DeleteBoard(last); err != nil {
		t.Fatal(err)
	}
	if next := add(); next <= last {
		t.Fatalf("number %d came back as %d", last, next)
	}
}
