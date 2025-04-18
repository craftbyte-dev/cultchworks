package feed_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/feed"
)

func alga(t *testing.T, key string) feed.Alga {
	t.Helper()
	a, err := feed.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestFind(t *testing.T) {
	if a := alga(t, " TETRA"); a.Equivalent() < 10 || a.Equivalent() > 11 {
		t.Errorf("%+v", a)
	}
	if alga(t, "iso").Equivalent() != 1 {
		t.Error("Isochrysis is not one Isochrysis")
	}
	_, err := feed.Find("spirulina")
	if err == nil || !strings.Contains(err.Error(), "chaet, iso, muel, pav, tetra") {
		t.Errorf("%v", err)
	}
	if len(feed.Algae()) != 5 {
		t.Error(len(feed.Algae()))
	}
}

func TestDensity(t *testing.T) {
	for day, want := range map[int]float64{0: 20, 2: 20, 3: 20, 4: 25, 10: 55, 22: 115, 23: 120, 40: 120} {
		if got := feed.Density(day); got != want {
			t.Errorf("day %d: %v, want %v", day, got, want)
		}
	}
}

func TestForLarvae(t *testing.T) {
	cs := []feed.Culture{{Alga: alga(t, "iso"), Cells: 8e6, Share: 0.5}, {Alga: alga(t, "chaet"), Cells: 12e6, Share: 0.5}}
	// Day 10 in 2000 L: 55 cells a microlitre, 15 still in the water, so 40 to add.
	ds := feed.ForLarvae(2000, 10, 15, cs)
	need := 40 * 2000 * 1e6
	if math.Abs(ds[0].Cells-need/2) > 1 || math.Abs(ds[0].Litres-need/2/8e6/1000) > 1e-9 {
		t.Errorf("%+v", ds[0])
	}
	// Chaetoceros calcitrans is about half an Isochrysis, so it takes nearly twice the cells.
	if math.Abs(ds[1].Cells-need/2*1.9) > 1 || math.Abs(ds[1].Litres-need/2*1.9/12e6/1000) > 1e-9 {
		t.Errorf("%+v", ds[1])
	}
	// A tank already over the day's density needs nothing.
	for _, d := range feed.ForLarvae(2000, 10, 80, cs) {
		if d.Litres != 0 {
			t.Errorf("%+v", d)
		}
	}
}

func TestForSpat(t *testing.T) {
	cs := []feed.Culture{{Alga: alga(t, "tetra"), Cells: 1e6, Share: 1}}
	// 5 kg of spat at 2%: 100 g of dry algae, 5e11 Tetraselmis cells, 500 L of culture.
	ds := feed.ForSpat(5, feed.DailyShare, cs)
	if math.Abs(ds[0].Cells-5e11) > 1e3 || math.Abs(ds[0].Litres-500) > 1e-6 {
		t.Errorf("%+v", ds[0])
	}
}
