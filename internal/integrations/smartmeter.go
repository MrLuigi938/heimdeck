package integrations

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

// smartmeter: the electricity meter, read through a device on its optical
// port that answers in the home network – no cloud. The devices name their
// values with OBIS codes (1.8.0 energy drawn, 2.8.0 energy fed in, 16.7.0
// power now), so a small reader per device turns its answer into the same
// values and the tile knows only those:
//   - IOmeter: GET /v1/reading – registers {obis "01-00:01.08.00*ff", value, unit};
//     GET /v1/status – reading head connected, battery, meter PIN.
//   - Stromleser one: GET /v1/data – a flat object {"1.8.0": "22641332.800 Wh", "16.7.0": "3.000 W"}.
//
// Meters show power and decimals only once their PIN is entered (asked from
// the grid operator); without it they give whole kWh – the tile shows what
// comes and adds the rest on its own once the meter sends it.
//
// The devices only know the counter, not the energy of a day: Heimdeck keeps
// the counter every five minutes (also when nobody looks, see Definition.Record)
// and works out today, yesterday, the month and the bars per day from it.

type smartmeter struct{}

func init() { register(smartmeter{}) }

// SavePoints stores values of a tile (set in server.New); the meter keeps its
// counter with it.
var SavePoints func(tileID int64, pts []DataPoint) error

// smartmeterIcon: a meter with a flash, drawn for Heimdeck.
var smartmeterIcon = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><title>Stromzähler</title><rect x="2" y="2" width="60" height="60" rx="14" fill="#1e3a5f"/><rect x="12" y="12" width="40" height="15" rx="3" fill="#0b1726"/><text x="32" y="24" font-family="monospace" font-size="10" font-weight="700" fill="#7dd3fc" text-anchor="middle">0427</text><path d="M35 31l-11 15h8l-3 11 12-16h-8l3-10z" fill="#facc15"/></svg>`))

const (
	meterSaveEvery = 5 * time.Minute
	meterImport    = "meter:import" // Wh
	meterExport    = "meter:export" // Wh
	meterPower     = "meter:power"  // W
)

var meterDevices = []string{"Automatisch erkennen", "IOmeter", "Stromleser one"}

func (smartmeter) Def() Definition {
	return Definition{
		ID: "smartmeter", Name: "Stromzähler (Smart Meter)", Icon: smartmeterIcon, Category: "Energie",
		Description: "Zählerstand, Verbrauch heute, gestern und im Monat, aktuelle Leistung und Kosten – vom Lesekopf am Stromzähler (IOmeter, Stromleser one), ohne Cloud",
		Setup: []string{
			"Als Adresse das Lesegerät im Heimnetz eintragen, z. B. http://192.168.178.50 – Heimdeck fragt es direkt, ohne Cloud.",
			"IOmeter: die Bridge eintragen (die Einheit an der Steckdose); ihre lokale API ist ab Werk an. Stromleser one: das Gerät selbst.",
			"Die aktuelle Leistung und Nachkommastellen gibt der Zähler erst heraus, wenn seine PIN eingegeben ist – die PIN gibt es kostenlos beim Netzbetreiber. Bis dahin zeigt die Kachel ganze kWh.",
			"Den Verbrauch je Tag rechnet Heimdeck aus den Zählerständen, die es alle fünf Minuten speichert – „Gestern“ und das Diagramm füllen sich ab dem Tag, an dem die Kachel angelegt wird.",
		},
		Fields: []Field{
			{Key: "device", Label: "Lesegerät", Type: "select", Options: meterDevices},
			{Key: "price", Label: "Strompreis je kWh (Cent)", Type: "text", Help: "Z. B. 32,5 – dann zeigt die Kachel auch die Kosten"},
			{Key: "days", Label: "Tage im Diagramm", Type: "select", Options: []string{"14", "7", "30", "kein Diagramm"}, Display: true},
		},
		HasWidget: true, Refresh: 15, Record: true,
	}
}

// meterReading is a device's answer in the tile's own terms.
type meterReading struct {
	Import, Export *float64 // Wh, counters
	T1, T2         *float64 // Wh, energy drawn per tariff
	Power          *float64 // W, drawn (+) or fed in (−)
	total          bool     // Power is the meter's own total (16.7.0)
	Time           time.Time
	Alerts         []string
	PinMissing     bool
}

// obisKey turns the ways devices write an OBIS code ("01-00:01.08.00*ff",
// "1-0:1.8.0*255", "1.8.0", "16.7") into "C.D.E" ("1.8.0").
func obisKey(s string) string {
	if i := strings.LastIndexByte(s, ':'); i >= 0 {
		s = s[i+1:]
	}
	suffix := ""
	if i := strings.IndexAny(s, "*&"); i >= 0 {
		s, suffix = s[:i], strings.ToLower(s[i+1:])
	}
	parts := strings.Split(strings.TrimSpace(s), ".")
	if len(parts) == 2 {
		parts = append(parts, "0")
	}
	if len(parts) != 3 {
		return ""
	}
	// IOmeter writes the bytes in hex, two digits each ("10.07.00*ff" is
	// 16.7.0*255); others write them in decimal ("16.7.0*255").
	base := 10
	if suffix == "ff" || (len(parts[0]) == 2 && len(parts[1]) == 2 && len(parts[2]) == 2) {
		base = 16
	}
	out := make([]string, 3)
	for i, p := range parts {
		n, err := strconv.ParseInt(p, base, 32)
		if err != nil {
			return ""
		}
		out[i] = strconv.Itoa(int(n))
	}
	return strings.Join(out, ".")
}

// meterScale returns the factor to Wh (energy) or W (power) for a unit.
func meterScale(unit string) (float64, bool) {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "wh", "w", "":
		return 1, true
	case "kwh", "kw":
		return 1000, true
	case "mwh", "mw":
		return 1e6, true
	}
	return 0, false
}

// set puts one OBIS value into the reading.
func (r *meterReading) set(obis string, v float64, unit string) {
	f, ok := meterScale(unit)
	if !ok || !finite(v) {
		return
	}
	v *= f
	p := &v
	switch obisKey(obis) {
	case "1.8.0":
		r.Import = p
	case "1.8.1":
		r.T1 = p
	case "1.8.2":
		r.T2 = p
	case "2.8.0":
		r.Export = p
	case "16.7.0":
		r.Power, r.total = p, true
	case "1.7.0": // drawn now; fed in comes as 2.7.0
		if r.total { // a meter that sends both: the total counts
			return
		}
		if r.Power == nil {
			r.Power = p
		} else {
			*r.Power += v
		}
	case "2.7.0":
		if r.total {
			return
		}
		n := -v
		if r.Power == nil {
			r.Power = &n
		} else {
			*r.Power += n
		}
	}
}

// ---- IOmeter ----

type iometerReading struct {
	Typename string `json:"__typename"`
	Meter    struct {
		Number  string `json:"number"`
		Reading struct {
			Time      string `json:"time"`
			Registers []struct {
				OBIS  string  `json:"obis"`
				Value float64 `json:"value"`
				Unit  string  `json:"unit"`
			} `json:"registers"`
		} `json:"reading"`
	} `json:"meter"`
}

type iometerStatus struct {
	Device struct {
		Core struct {
			ConnectionStatus string `json:"connectionStatus"`
			PowerStatus      string `json:"powerStatus"`
			BatteryLevel     *int   `json:"batteryLevel"`
			AttachmentStatus string `json:"attachmentStatus"`
			PinStatus        string `json:"pinStatus"`
		} `json:"core"`
	} `json:"device"`
}

var errNotThisDevice = errors.New("not this device")

func (smartmeter) iometer(ctx context.Context, in *Instance) (*meterReading, error) {
	var res iometerReading
	if err := in.do(ctx, request{path: "/v1/reading"}, &res); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(res.Typename, "iometer.reading") {
		return nil, errNotThisDevice
	}
	r := &meterReading{}
	for _, reg := range res.Meter.Reading.Registers {
		r.set(reg.OBIS, reg.Value, reg.Unit)
	}
	r.Time, _ = time.Parse(time.RFC3339, res.Meter.Reading.Time)
	// The status changes slowly: asked once a minute.
	st, err := remember(in, "iometer-status", time.Minute, func() (iometerStatus, error) {
		var st iometerStatus
		return st, in.do(ctx, request{path: "/v1/status"}, &st)
	})
	if err == nil {
		c := st.Device.Core
		switch {
		case c.ConnectionStatus != "" && c.ConnectionStatus != "connected":
			r.Alerts = append(r.Alerts, in.T("Die Bridge erreicht den Lesekopf am Zähler nicht"))
		case c.AttachmentStatus != "" && c.AttachmentStatus != "attached":
			r.Alerts = append(r.Alerts, in.T("Der Lesekopf sitzt nicht am Zähler"))
		}
		if c.PowerStatus == "battery" && c.BatteryLevel != nil && *c.BatteryLevel <= 15 {
			r.Alerts = append(r.Alerts, in.T("Akku des Lesekopfs: %d %%", *c.BatteryLevel))
		}
		r.PinMissing = c.PinStatus == "missing"
	}
	return r, nil
}

// ---- Stromleser one ----

func (smartmeter) stromleser(ctx context.Context, in *Instance) (*meterReading, error) {
	var res map[string]any
	if err := in.do(ctx, request{path: "/v1/data"}, &res); err != nil {
		return nil, err
	}
	r := &meterReading{}
	found := false
	for k, raw := range res {
		if obisKey(k) == "" {
			continue
		}
		var v float64
		unit := ""
		switch x := raw.(type) {
		case float64:
			v = x
		case string: // "22641332.800 Wh"
			f := strings.Fields(x)
			if len(f) == 0 {
				continue
			}
			n, err := strconv.ParseFloat(f[0], 64)
			if err != nil {
				continue
			}
			v = n
			if len(f) > 1 {
				unit = f[1]
			}
		default:
			continue
		}
		found = true
		r.set(k, v, unit)
	}
	if !found {
		return nil, errNotThisDevice
	}
	if ts, ok := res["timestamp"].(string); ok {
		if n, err := strconv.ParseInt(ts, 10, 64); err == nil {
			r.Time = time.Unix(n, 0)
		}
	}
	return r, nil
}

// meterKind remembers which device auto-detection found at an address.
var meterKind sync.Map

func (m smartmeter) read(ctx context.Context, in *Instance) (*meterReading, error) {
	readers := map[string]func(context.Context, *Instance) (*meterReading, error){
		"IOmeter": m.iometer, "Stromleser one": m.stromleser,
	}
	if f, ok := readers[in.V("device")]; ok {
		r, err := f(ctx, in)
		if errors.Is(err, errNotThisDevice) {
			return nil, in.Errorf("unter dieser Adresse antwortet kein %s", in.V("device"))
		}
		return r, err
	}
	key := in.cacheKey("meter-kind")
	if k, ok := meterKind.Load(key); ok {
		if r, err := readers[k.(string)](ctx, in); !errors.Is(err, errNotThisDevice) {
			return r, err
		}
		meterKind.Delete(key)
	}
	for _, k := range meterDevices[1:] {
		r, err := readers[k](ctx, in)
		if err == nil {
			meterKind.Store(key, k)
			return r, nil
		}
		var he *HTTPError
		if !errors.Is(err, errNotThisDevice) && !errors.As(err, &he) && !errors.Is(err, ErrNotJSON) {
			return nil, err // not reachable at all: no use asking the next path
		}
	}
	return nil, in.Errorf("unter dieser Adresse antwortet kein bekanntes Lesegerät (IOmeter, Stromleser one)")
}

func (m smartmeter) Test(ctx context.Context, in *Instance) error {
	r, err := m.read(ctx, in)
	if err != nil {
		return err
	}
	if r.Import == nil && r.Power == nil {
		return in.Errorf("Das Lesegerät liefert noch keine Zählerwerte – sitzt der Lesekopf am Zähler?")
	}
	return nil
}

// meterLastSave: when a tile last stored its counter.
var meterLastSave sync.Map

func (smartmeter) save(in *Instance, r *meterReading, now time.Time) {
	if SavePoints == nil || in.TileID == 0 {
		return
	}
	if t, ok := meterLastSave.Load(in.TileID); ok && now.Sub(t.(time.Time)) < meterSaveEvery-10*time.Second {
		return
	}
	var pts []DataPoint
	ms := now.UnixMilli()
	for name, v := range map[string]*float64{meterImport: r.Import, meterExport: r.Export, meterPower: r.Power} {
		if v != nil {
			pts = append(pts, DataPoint{Name: name, T: ms, Value: *v})
		}
	}
	if len(pts) > 0 && SavePoints(in.TileID, pts) == nil {
		meterLastSave.Store(in.TileID, now)
	}
}

// meterMaxGap: how old the value before a point in time may be to stand for it.
const meterMaxGap = 3 * time.Hour

// meterBase is the counter at a time: the last stored value at or before it
// (exact) – or, when the records begin later or have a gap there, the value
// closest to it. After a gap of days the use of all those days would otherwise
// count as today's.
func meterBase(list []DataPoint, t time.Time) (v float64, exact, ok bool) {
	ms := t.UnixMilli()
	after := len(list)
	for i, p := range list {
		if p.T > ms {
			after = i
			break
		}
	}
	switch {
	case len(list) == 0:
		return 0, false, false
	case after == 0:
		return list[0].Value, false, true
	}
	before := list[after-1]
	if ms-before.T <= meterMaxGap.Milliseconds() {
		return before.Value, true, true
	}
	if after < len(list) && list[after].T-ms < ms-before.T {
		return list[after].Value, false, true
	}
	return before.Value, false, true
}

// meterUsed is the use since a time in Wh. A counter below its old value was
// replaced: then the steps upwards count, before and after the change.
func meterUsed(list []DataPoint, base, cur float64, since time.Time) float64 {
	if cur >= base {
		return cur - base
	}
	sum, last := 0.0, base
	for _, p := range list {
		if p.T > since.UnixMilli() {
			sum += max(p.Value-last, 0)
			last = p.Value
		}
	}
	return sum + max(cur-last, 0)
}

func midnight(t time.Time) time.Time {
	y, mo, d := t.Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
}

// kwh formats Wh as kWh with thousands separators and the given decimals.
func kwh(in *Instance, wh float64, dec int) string {
	v := wh / 1000
	if v < 0 {
		v = 0
	}
	if dec <= 0 {
		return in.Num(int(math.Round(v))) + " kWh"
	}
	p := math.Pow(10, float64(dec))
	v = math.Round(v*p) / p
	whole := int(v)
	frac := fmt.Sprintf("%0*d", dec, int(math.Round((v-float64(whole))*p)))
	sep := ","
	if in.Lang == "en" {
		sep = "."
	}
	return in.Num(whole) + sep + frac + " kWh"
}

func money(in *Instance, euro float64) string {
	s := fmt.Sprintf("%.2f €", euro)
	if in.Lang != "en" {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// meterPrice reads the price in cent per kWh ("32,5"); 0 when not set.
func meterPrice(in *Instance) float64 {
	p, err := strconv.ParseFloat(strings.ReplaceAll(in.V("price"), ",", "."), 64)
	if err != nil || p <= 0 || p > 1000 {
		return 0
	}
	return p
}

func (m smartmeter) Fetch(ctx context.Context, in *Instance) (*Widget, error) {
	r, err := m.read(ctx, in)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	m.save(in, r, now)
	return m.widget(in, r, now), nil
}

func (m smartmeter) widget(in *Instance, r *meterReading, now time.Time) *Widget {
	w := &Widget{Alerts: r.Alerts}
	// Whole kWh from a meter without PIN: no decimals that are always ",0".
	dec := 0
	if r.Power != nil || (r.Import != nil && math.Mod(*r.Import, 1000) != 0) {
		dec = 1
	}
	if r.Power != nil {
		w.Stats = append(w.Stats, Stat{Label: in.T("Leistung"), Value: kw(in, *r.Power), Tone: toneIf(*r.Power < 0, "ok")})
	}

	days := 14
	if n, err := strconv.Atoi(in.V("days")); err == nil && n > 0 && n <= 60 {
		days = n
	} else if in.V("days") == "kein Diagramm" {
		days = 0
	}
	today := midnight(now)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	from := today.AddDate(0, 0, -max(days, 1))
	if monthStart.Before(from) {
		from = monthStart
	}
	var hist map[string][]DataPoint
	if DataPoints != nil && in.TileID != 0 {
		hist, _ = DataPoints(in.TileID, from.Add(-6*time.Hour))
	}
	imp := hist[meterImport]
	price := meterPrice(in)
	if r.Import != nil {
		cur := *r.Import
		if base, _, ok := meterBase(imp, today); ok {
			used := meterUsed(imp, base, cur, today)
			w.Stats = append(w.Stats, Stat{Label: in.T("Heute"), Value: kwh(in, used, dec)})
			if price > 0 {
				w.Stats = append(w.Stats, Stat{Label: in.T("Kosten heute"), Value: money(in, used/1000*price/100)})
			}
		}
		if y, exact, ok := meterBase(imp, today.AddDate(0, 0, -1)); ok && exact {
			if t, exact, _ := meterBase(imp, today); exact && t >= y {
				w.Stats = append(w.Stats, Stat{Label: in.T("Gestern"), Value: kwh(in, t-y, dec)})
			}
		}
		if base, _, ok := meterBase(imp, monthStart); ok {
			used := meterUsed(imp, base, cur, monthStart)
			w.Stats = append(w.Stats, Stat{Label: in.T("Diesen Monat"), Value: kwh(in, used, dec)})
			if price > 0 {
				w.Stats = append(w.Stats, Stat{Label: in.T("Kosten im Monat"), Value: money(in, used/1000*price/100)})
			}
		}
		w.Stats = append(w.Stats, Stat{Label: in.T("Zählerstand"), Value: kwh(in, cur, dec)})
	}
	if r.T1 != nil && r.T2 != nil && *r.T2 > 0 {
		w.Stats = append(w.Stats,
			Stat{Label: in.T("Tarif 1"), Value: kwh(in, *r.T1, dec)},
			Stat{Label: in.T("Tarif 2"), Value: kwh(in, *r.T2, dec)})
	}
	if r.Export != nil && *r.Export > 0 {
		w.Stats = append(w.Stats, Stat{Label: in.T("Eingespeist"), Value: kwh(in, *r.Export, dec)})
	}

	// Bars per day: only days whose start lies within the records.
	if days > 0 && r.Import != nil && len(imp) > 0 {
		ch := Chart{ID: "days", Title: in.T("Verbrauch je Tag"), Kind: "stacked", Unit: "kWh", Step: 86400000,
			Series: []ChartSeries{{Name: in.T("Verbrauch")}}}
		for i := days - 1; i >= 0; i-- {
			start := today.AddDate(0, 0, -i)
			a, exact, ok := meterBase(imp, start)
			if !ok || !exact {
				continue
			}
			b := *r.Import
			if i > 0 {
				if b, exact, _ = meterBase(imp, today.AddDate(0, 0, -i+1)); !exact {
					continue
				}
			}
			ch.Times = append(ch.Times, start.UnixMilli())
			ch.Series[0].Values = append(ch.Series[0].Values, math.Round(math.Max(b-a, 0))/1000)
		}
		if len(ch.Times) >= 2 {
			w.Charts = append(w.Charts, ch)
		}
	}
	// Power over the last 24 hours, once the meter sends it.
	if pw := hist[meterPower]; r.Power != nil && len(pw) >= 2 {
		ch := Chart{ID: "power", Title: in.T("Leistung · 24 Std."), Kind: "area", Unit: "W",
			Series: []ChartSeries{{Name: in.T("Leistung")}}}
		since := now.Add(-24 * time.Hour).UnixMilli()
		for _, p := range pw {
			if p.T >= since {
				ch.Times = append(ch.Times, p.T)
				ch.Series[0].Values = append(ch.Series[0].Values, p.Value)
			}
		}
		if len(ch.Times) >= 2 {
			w.Charts = append(w.Charts, ch)
		}
	}

	if !r.Time.IsZero() && now.Sub(r.Time) > time.Hour {
		w.Alerts = append(w.Alerts, in.T("Letzter Zählerwert %s", in.Since(r.Time)))
	}
	if r.Power == nil && r.PinMissing {
		w.Alerts = append(w.Alerts, in.T("Ohne Zähler-PIN nur ganze kWh und keine aktuelle Leistung – die PIN gibt es beim Netzbetreiber"))
	}
	return w
}
