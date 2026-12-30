package integrations

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"time"
)

// SunTimes is when the sun rises and sets at a place on a day (NOAA's
// approximation, good to a minute or two). ok is false where it does neither
// that day (polar day and night).
func SunTimes(lat, lon float64, day time.Time) (rise, set time.Time, ok bool) {
	rad := math.Pi / 180
	noonUTC := time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, time.UTC)
	jd := float64(noonUTC.Unix())/86400 + 2440587.5
	n := math.Round(jd - 2451545.0 + 0.0008)
	js := n - lon/360
	m := math.Mod(357.5291+0.98560028*js, 360)
	c := 1.9148*math.Sin(m*rad) + 0.02*math.Sin(2*m*rad) + 0.0003*math.Sin(3*m*rad)
	l := math.Mod(m+c+180+102.9372, 360)
	transit := 2451545.0 + js + 0.0053*math.Sin(m*rad) - 0.0069*math.Sin(2*l*rad)
	dec := math.Asin(math.Sin(l*rad) * math.Sin(23.4397*rad))
	cosH := (math.Sin(-0.833*rad) - math.Sin(lat*rad)*math.Sin(dec)) / (math.Cos(lat*rad) * math.Cos(dec))
	if cosH < -1 || cosH > 1 {
		return time.Time{}, time.Time{}, false
	}
	h := math.Acos(cosH) / rad / 360
	at := func(jd float64) time.Time {
		return time.Unix(int64(math.Round((jd-2440587.5)*86400)), 0).In(day.Location())
	}
	return at(transit - h), at(transit + h), true
}

// WeatherCoords is where the place of a weather tile is.
func WeatherCoords(ctx context.Context, in *Instance) (lat, lon float64, err error) {
	p, err := weather{}.place(ctx, in)
	return p.Lat, p.Lon, err
}

// JSONAt reads one value out of a JSON document by its path ("data.0.name"),
// as the custom API tile does.
func JSONAt(data any, path string) (string, bool) {
	v, ok := lookup(data, strings.TrimSpace(path))
	if !ok || v == nil {
		return "", false
	}
	if s, ok := v.(string); ok {
		return s, true
	}
	b, err := json.Marshal(v)
	return string(b), err == nil
}
