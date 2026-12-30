package server

import (
	"testing"
	"time"
)

func TestCountdownLine(t *testing.T) {
	now := time.Date(2026, 12, 30, 23, 30, 0, 0, time.Local)
	for _, c := range []struct {
		date   string
		yearly bool
		want   string
	}{
		{"2027-01-11", false, "- countdown: Urlaub – in 12 days (2027-01-11)"},
		{"2026-12-30", false, "- countdown: Urlaub – TODAY (2026-12-30)"},
		{"1990-12-31", true, "- countdown: Urlaub – tomorrow (2026-12-31)"},
		{"1990-12-29", true, "- countdown: Urlaub – in 364 days (2027-12-29)"},
		{"2026-12-01", false, ""},
		{"", false, ""},
	} {
		if got := countdownLine("Urlaub", c.date, c.yearly, now); got != c.want {
			t.Errorf("%s: %q, want %q", c.date, got, c.want)
		}
	}
}
