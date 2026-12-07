package integrations

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestObisKey(t *testing.T) {
	cases := []struct{ in, want string }{
		{"01-00:01.08.00*ff", "1.8.0"}, {"1-0:2.8.0*255", "2.8.0"}, {"1.8.1", "1.8.1"}, {"16.7", "16.7.0"},
		{"01-00:10.07.00*ff", "16.7.0"}, {"1-0:16.7.0*255", "16.7.0"}, {"01-00:02.08.00*ff", "2.8.0"}, {"device_id", ""}, {"RSSI", ""},
	}
	for _, c := range cases {
		if got := obisKey(c.in); got != c.want {
			t.Errorf("obisKey(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// An IOmeter bridge without the meter PIN, as a real one answers: whole kWh,
// no power, pinStatus "missing".
const iometerNoPin = `{"__typename":"iometer.reading.v1","installationId":"x","meter":{"number":"1DZG0000000000","reading":{"time":"%s","registers":[
	{"obis":"01-00:01.08.00*ff","value":3877000,"unit":"Wh"},
	{"obis":"01-00:01.08.01*ff","value":2922000,"unit":"Wh"},
	{"obis":"01-00:01.08.02*ff","value":954000,"unit":"Wh"}]}}}`

const iometerStatusJSON = `{"__typename":"iometer.status.v1","meter":{"number":"1DZG0000000000"},"device":{"bridge":{"rssi":-62},"id":"y",
	"core":{"connectionStatus":"connected","rssi":-84,"powerStatus":"battery","batteryLevel":100,"attachmentStatus":"attached","pinStatus":"missing"}}}`

func meterServer(t *testing.T, routes map[string]string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func meterStats(w *Widget) map[string]string {
	m := map[string]string{}
	for _, s := range w.Stats {
		m[s.Label] = s.Value
	}
	return m
}

func TestSmartmeterIOmeter(t *testing.T) {
	now := time.Now()
	srv := meterServer(t, map[string]string{
		"/v1/reading": strings.Replace(iometerNoPin, "%s", now.UTC().Format(time.RFC3339), 1),
		"/v1/status":  iometerStatusJSON,
	})
	// Stored counters: yesterday 00:00 at 3 870 kWh, today 00:00 at 3 874 kWh.
	today := midnight(now)
	oldDP, oldSave := DataPoints, SavePoints
	t.Cleanup(func() { DataPoints, SavePoints = oldDP, oldSave })
	var saved []DataPoint
	SavePoints = func(id int64, pts []DataPoint) error { saved = append(saved, pts...); return nil }
	DataPoints = func(id int64, since time.Time) (map[string][]DataPoint, error) {
		return map[string][]DataPoint{meterImport: {
			{T: today.AddDate(0, 0, -1).Add(-2 * time.Minute).UnixMilli(), Value: 3870000},
			{T: today.Add(-3 * time.Minute).UnixMilli(), Value: 3874000},
			{T: today.Add(time.Minute).UnixMilli(), Value: 3874000},
		}}, nil
	}
	in := &Instance{BaseURL: srv.URL, Values: map[string]string{"price": "30"}, Client: srv.Client(), Lang: "de", TileID: 4711}
	m := smartmeter{}
	if err := m.Test(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	w, err := m.Fetch(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	st := meterStats(w)
	if st["Zählerstand"] != "3.877 kWh" || st["Heute"] != "3 kWh" || st["Gestern"] != "4 kWh" ||
		st["Kosten heute"] != "0,90 €" || st["Tarif 1"] != "2.922 kWh" || st["Tarif 2"] != "954 kWh" {
		t.Fatalf("stats %v", st)
	}
	if _, ok := st["Leistung"]; ok {
		t.Fatal("power without PIN")
	}
	if len(w.Alerts) != 1 || !strings.Contains(w.Alerts[0], "PIN") {
		t.Fatalf("alerts %v", w.Alerts)
	}
	// Two days with a known start: yesterday (4 kWh) and today (3 kWh).
	if len(w.Charts) != 1 || len(w.Charts[0].Times) != 2 || w.Charts[0].Series[0].Values[0] != 4 || w.Charts[0].Series[0].Values[1] != 3 {
		t.Fatalf("chart %+v", w.Charts)
	}
	if len(saved) != 1 || saved[0].Name != meterImport || saved[0].Value != 3877000 {
		t.Fatalf("saved %+v", saved)
	}
	// Within five minutes the counter is not stored again.
	m.Fetch(context.Background(), in)
	if len(saved) != 1 {
		t.Fatalf("saved again %+v", saved)
	}
	meterLastSave.Delete(in.TileID)
}

// Stromleser one with a PIN: decimals, power, feed-in – found by auto-detection
// (the IOmeter path answers 404).
func TestSmartmeterStromleser(t *testing.T) {
	srv := meterServer(t, map[string]string{"/v1/data": `{"device_id":"STROM_ONE_1","timestamp":"1761908828",
		"1.8.0":"22641332.800 Wh","1.8.1":"1.000 kWh","2.8.0":"1500.5 Wh","16.7.0":"-1234.000 W","RSSI":"-54dBm"}`})
	in := &Instance{BaseURL: srv.URL, Values: map[string]string{}, Client: srv.Client(), Lang: "de"}
	w, err := smartmeter{}.Fetch(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	st := meterStats(w)
	if st["Leistung"] != "-1,2 kW" || st["Zählerstand"] != "22.641,3 kWh" || st["Eingespeist"] != "1,5 kWh" {
		t.Fatalf("stats %v", st)
	}
	if w.Stats[0].Tone != "ok" {
		t.Fatalf("feed-in tone %q", w.Stats[0].Tone)
	}
	// The wrong device chosen by hand says so.
	in.Values["device"] = "IOmeter"
	if _, err := (smartmeter{}).Fetch(context.Background(), in); err == nil {
		t.Fatal("IOmeter on a Stromleser")
	}
}

func TestSmartmeterUnknown(t *testing.T) {
	srv := meterServer(t, map[string]string{"/v1/data": `{"hello":"world"}`})
	in := &Instance{BaseURL: srv.URL, Values: map[string]string{}, Client: srv.Client(), Lang: "de"}
	if _, err := (smartmeter{}).Fetch(context.Background(), in); err == nil || !strings.Contains(err.Error(), "kein bekanntes Lesegerät") {
		t.Fatalf("err %v", err)
	}
}
