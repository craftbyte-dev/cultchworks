package depuration_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/depuration"
	"github.com/craftbyte-dev/cultchworks/species"
)

func find(t *testing.T, key string) species.Species {
	t.Helper()
	s, err := species.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var tank = depuration.Tank{Litres: 2400, TrayArea: 12, Flow: 2700}

func TestEverySpeciesCanBePurified(t *testing.T) {
	for _, s := range species.All() {
		if !(s.DepurateSalinity >= s.SalinityLow && s.DepurateSalinity < s.SalinityHigh) {
			t.Errorf("%s purifies from salinity %v and grows in %v to %v", s.Key, s.DepurateSalinity, s.SalinityLow,
				s.SalinityHigh)
		}
		if !(s.Depurate < depuration.Warmest) || depuration.Load[s.Group] == 0 {
			t.Errorf("%s has no water warm enough or no tray load", s.Key)
		}
	}
}

func TestChecksPass(t *testing.T) {
	b := depuration.Batch{Species: find(t, "pacific"), Kg: 600, Temp: 11, Salinity: 31, Hours: 42}
	cs := depuration.Checks(tank, b)
	if len(cs) != 6 || !depuration.Passes(cs) {
		t.Fatalf("%+v", cs)
	}
	want := map[string]float64{depuration.Temperature: 11, depuration.Salinity: 31, depuration.TrayLoad: 50,
		depuration.Water: 4, depuration.UV: 1.125, depuration.Cycle: 42}
	for _, c := range cs {
		if math.Abs(c.Have-want[c.Name]) > 1e-9 {
			t.Errorf("%s has %v, want %v", c.Name, c.Have, want[c.Name])
		}
	}
	if cs[0].Least != 8 || cs[0].Most != depuration.Warmest || cs[1].Least != 20.5 || !math.IsInf(cs[1].Most, 1) {
		t.Errorf("%+v %+v", cs[0], cs[1])
	}
}

func TestEachCheckFailsAlone(t *testing.T) {
	good := depuration.Batch{Species: find(t, "mussel"), Kg: 700, Temp: 11, Salinity: 31, Hours: 42}
	for name, spoil := range map[string]func(*depuration.Tank, *depuration.Batch){
		depuration.Temperature: func(_ *depuration.Tank, b *depuration.Batch) { b.Temp = 4.9 },
		depuration.Salinity:    func(_ *depuration.Tank, b *depuration.Batch) { b.Salinity = 18.9 },
		depuration.TrayLoad:    func(tk *depuration.Tank, _ *depuration.Batch) { tk.TrayArea = 9.9 },
		depuration.Water:       func(tk *depuration.Tank, _ *depuration.Batch) { tk.Litres, tk.Flow = 2000, 2000 },
		depuration.UV:          func(tk *depuration.Tank, _ *depuration.Batch) { tk.Flow = 2399 },
		depuration.Cycle:       func(_ *depuration.Tank, b *depuration.Batch) { b.Hours = 41.5 },
	} {
		tk, b := tank, good
		if !depuration.Passes(depuration.Checks(tk, b)) {
			t.Fatal("the good batch fails")
		}
		spoil(&tk, &b)
		for _, c := range depuration.Checks(tk, b) {
			if c.OK() != (c.Name != name) {
				t.Errorf("spoiling %s: %s ok %v", name, c.Name, c.OK())
			}
		}
	}
	// Too warm fails as surely as too cold.
	hot := good
	hot.Temp = 20.5
	if depuration.Checks(tank, hot)[0].OK() {
		t.Error("20.5 C passed")
	}
}

func TestMostAndReady(t *testing.T) {
	// Oysters are held by their trays, mussels by the water.
	if m := depuration.Most(tank, find(t, "pacific")); m != 600 {
		t.Errorf("%v", m)
	}
	if m := depuration.Most(tank, find(t, "mussel")); m != 800 {
		t.Errorf("%v", m)
	}
	start := time.Date(2025, 4, 7, 8, 0, 0, 0, time.UTC)
	b := depuration.Batch{Start: start, Hours: 42.5}
	if got := b.Ready(); !got.Equal(time.Date(2025, 4, 9, 2, 30, 0, 0, time.UTC)) {
		t.Errorf("%v", got)
	}
}
