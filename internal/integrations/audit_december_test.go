package integrations

import (
	"testing"
	"time"
)

func TestDataSourceRoundNumbers(t *testing.T) {
	in := &Instance{Lang: "de"}
	for v, want := range map[float64]string{100: "100 W", 230: "230 W", 1500: "1500 W", -300: "-300 W", 230.4: "230 W", 12.5: "12,5 W", 0.001: "0 W", -0.001: "0 W", 1.239: "1,24 W", 20: "20 W"} {
		if got := in.dsValue(v, "W"); got != want {
			t.Errorf("%v: %q, want %q", v, got, want)
		}
	}
}

func TestMeterGapsAndExchange(t *testing.T) {
	day := time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local)
	at := func(d time.Duration, v float64) DataPoint { return DataPoint{T: day.Add(d).UnixMilli(), Value: v} }
	// Four days without records: they are not today's use.
	list := []DataPoint{at(-96*time.Hour, 1000), at(8*time.Hour, 41000), at(9*time.Hour, 42000)}
	if v, exact, ok := meterBase(list, day); !ok || exact || v != 41000 {
		t.Errorf("after a gap: %v %v %v", v, exact, ok)
	}
	if v, exact, _ := meterBase([]DataPoint{at(-5*time.Minute, 7), at(time.Minute, 8)}, day); !exact || v != 7 {
		t.Errorf("without a gap: %v %v", v, exact)
	}
	// A new meter starts at 0: 2 kWh on the old one, 3 on the new one.
	list = []DataPoint{at(-time.Minute, 100000), at(time.Hour, 102000), at(2*time.Hour, 0), at(3*time.Hour, 2500)}
	if used := meterUsed(list, 100000, 3000, day); used != 5000 {
		t.Errorf("after the exchange: %v", used)
	}
}

func TestMeterTotalPowerWins(t *testing.T) {
	for _, order := range [][]string{{"16.7.0", "1.7.0", "2.7.0"}, {"1.7.0", "2.7.0", "16.7.0"}, {"1.7.0", "16.7.0", "2.7.0"}} {
		var r meterReading
		for _, code := range order {
			r.set(code, map[string]float64{"16.7.0": 500, "1.7.0": 500, "2.7.0": 0}[code], "W")
		}
		if *r.Power != 500 {
			t.Errorf("%v: %v", order, *r.Power)
		}
	}
}
