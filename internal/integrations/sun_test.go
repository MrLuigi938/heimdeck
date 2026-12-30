package integrations

import (
	"testing"
	"time"
)

func TestSunTimes(t *testing.T) {
	berlin := time.FixedZone("CET", 3600)
	summer := time.FixedZone("CEST", 7200)
	for _, c := range []struct {
		lat, lon  float64
		day       time.Time
		rise, set string
	}{
		{52.52, 13.40, time.Date(2026, 12, 21, 9, 0, 0, 0, berlin), "08:15", "15:54"},
		{52.52, 13.40, time.Date(2026, 6, 21, 9, 0, 0, 0, summer), "04:43", "21:33"},
	} {
		rise, set, ok := SunTimes(c.lat, c.lon, c.day)
		near := func(got time.Time, want string) bool {
			w, _ := time.ParseInLocation("2006-01-02 15:04", c.day.Format("2006-01-02 ")+want, c.day.Location())
			d := got.Sub(w)
			return d > -4*time.Minute && d < 4*time.Minute
		}
		if !ok || !near(rise, c.rise) || !near(set, c.set) {
			t.Errorf("%s: %s – %s, want %s – %s", c.day, rise, set, c.rise, c.set)
		}
	}
	if _, _, ok := SunTimes(78, 15, time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)); ok {
		t.Error("polar day has no sunrise")
	}
}
