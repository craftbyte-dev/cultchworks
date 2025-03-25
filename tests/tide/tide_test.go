package tide_test

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/tide"
)

func site(t *testing.T, body string) tide.Site {
	t.Helper()
	s, err := tide.Read(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const m2Only = `{"site": "test", "z0_m": 3, "epoch": "2025-01-01 00:00",
	"constituents": [{"name": "m2", "amplitude_m": 2, "phase_deg": 57.9682084}]}`

func at(s string) time.Time {
	t, err := time.Parse(tide.TimeLayout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestAOneWaveTide(t *testing.T) {
	s := site(t, m2Only)
	// The phase is two hours of M2, so the first high is at 02:00 and the next low half a
	// period later.
	if h := s.Height(at("2025-01-01 02:00")); math.Abs(h-5) > 1e-9 {
		t.Errorf("high %v", h)
	}
	turns := s.Turns(at("2025-01-01 00:00"), at("2025-01-02 00:00"))
	if len(turns) != 4 {
		t.Fatalf("%+v", turns)
	}
	speed := 28.9841042
	period := time.Duration(360 / speed * float64(time.Hour))
	for i, x := range turns {
		want := at("2025-01-01 02:00").Add(time.Duration(i) * period / 2).Round(time.Minute)
		if d := x.At.Sub(want); d < -time.Minute || d > time.Minute || x.High != (i%2 == 0) {
			t.Errorf("turn %d at %v, want %v", i, x.At, want)
		}
		if want := 3 + 2*map[bool]float64{true: 1, false: -1}[x.High]; math.Abs(x.Height-want) > 1e-4 {
			t.Errorf("turn %d height %v", i, x.Height)
		}
	}
}

func TestTurnsAlternate(t *testing.T) {
	fh, err := os.Open("../../examples/bay3-tide.json")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	s, err := tide.Read(fh)
	if err != nil {
		t.Fatal(err)
	}
	turns := s.Turns(at("2025-01-01 00:00"), at("2025-03-01 00:00"))
	// About two highs and two lows a day for 59 days.
	if len(turns) < 225 || len(turns) > 232 {
		t.Errorf("%d turns", len(turns))
	}
	for i := 1; i < len(turns); i++ {
		a, b := turns[i-1], turns[i]
		if a.High == b.High || !b.At.After(a.At) || (b.High && b.Height <= a.Height) || (!b.High && b.Height >= a.Height) {
			t.Fatalf("turns %+v then %+v", a, b)
		}
		if gap := b.At.Sub(a.At).Hours(); gap < 4.5 || gap > 8 {
			t.Fatalf("%v hours between turns at %v", gap, a.At)
		}
	}
}

func TestReadRefusals(t *testing.T) {
	for body, want := range map[string]string{
		``:             "empty",
		`{"site": "x"`: "the site file",
		`{"site": "", "z0_m": 3, "epoch": "2025-01-01 00:00", "constituents": [{"name": "M2"}]}`:                     "no name",
		`{"site": "x", "z0_m": 30, "epoch": "2025-01-01 00:00", "constituents": [{"name": "M2"}]}`:                   "not a tide",
		`{"site": "x", "z0_m": 3, "epoch": "1 Jan", "constituents": [{"name": "M2"}]}`:                               "epoch",
		`{"site": "x", "z0_m": 3, "epoch": "2025-01-01 00:00", "constituents": []}`:                                  "no constituents",
		`{"site": "x", "z0_m": 3, "epoch": "2025-01-01 00:00", "constituents": [{"name": "Z9"}]}`:                    `"Z9" is not`,
		`{"site": "x", "z0_m": 3, "epoch": "2025-01-01 00:00", "constituents": [{"name": "M2"}, {"name": "m2"}]}`:    "M2 is given twice",
		`{"site": "x", "z0_m": 3, "epoch": "2025-01-01 00:00", "constituents": [{"name": "M2", "amplitude_m": -1}]}`: "amplitude",
		`{"site": "x", "z0_m": 3, "epoch": "2025-01-01 00:00", "constituents": [{"name": "M2", "phase_deg": 400}]}`:  "phase",
		`{"site": "x", "z0_m": 3, "epoch": "2025-01-01 00:00", "colour": "blue", "constituents": [{"name": "M2"}]}`:  "unknown field",
	} {
		if _, err := tide.Read(strings.NewReader(body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", body, err, want)
		}
	}
}

func TestBelowTheMeanIsHalfTheTime(t *testing.T) {
	s := site(t, m2Only)
	speed := 28.9841042
	period := 360 / speed
	// Four whole periods from a high water.
	from := at("2025-01-01 02:00")
	ws := s.Below(from, from.Add(time.Duration(4*period*float64(time.Hour))), 3)
	total := 0.0
	for i, w := range ws {
		total += w.Hours()
		if math.Abs(w.Lowest-1) > 1e-3 {
			t.Errorf("window %d lowest %v", i, w.Lowest)
		}
		// The water falls through the mean a quarter period after high water.
		{
			sinceHigh := w.From.Sub(at("2025-01-01 02:00")).Hours()
			k := math.Round((sinceHigh - period/4) / period)
			if d := sinceHigh - period/4 - k*period; math.Abs(d) > 1.0/60 {
				t.Errorf("window %d starts %v h off", i, d)
			}
		}
	}
	if len(ws) != 4 || math.Abs(total-2*period) > 2.0/60 {
		t.Errorf("below the mean %v h of %v in %d windows", total, 4*period, len(ws))
	}
	if ws := s.Below(at("2025-01-01 00:00"), at("2025-01-02 00:00"), 0.5); len(ws) != 0 {
		t.Errorf("below the lowest low %+v", ws)
	}
	if ws := s.Below(at("2025-01-01 00:00"), at("2025-01-02 00:00"), 6); len(ws) != 1 || ws[0].Hours() != 24 {
		t.Errorf("below the highest high %+v", ws)
	}
}
