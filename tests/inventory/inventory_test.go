package inventory_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/inventory"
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

func sums(bs []inventory.Band) (float64, float64) {
	n, kg := 0.0, 0.0
	for _, b := range bs {
		n += b.Count
		kg += b.Kg
	}
	return n, kg
}

func TestSplitAccountsForEveryOyster(t *testing.T) {
	p := find(t, "pacific")
	for _, mean := range []float64{20, 55, 70, 78, 95, 140} {
		bs := inventory.Split(p, 100000, mean)
		if len(bs) != 5 || bs[0].Grade != "1" || bs[4].Grade != inventory.Undersize {
			t.Fatalf("%+v", bs)
		}
		n, kg := sums(bs)
		if math.Abs(n-100000) > 1e-6 {
			t.Errorf("%v mm: %v oysters", mean, n)
		}
		// The weight of the spread lot is more than at the mean length, as weight grows
		// faster than length, but not by much at this spread.
		atMean := 100000 * p.Weight(mean) / 1000
		if !(kg > atMean && kg < atMean*1.25) {
			t.Errorf("%v mm: %v kg against %v at the mean", mean, kg, atMean)
		}
		for _, b := range bs {
			if b.Count < 0 || b.Kg < 0 {
				t.Errorf("%+v", b)
			}
		}
	}
}

func TestSplitSits(t *testing.T) {
	p := find(t, "pacific")
	// Small seed is all under; big oysters are nearly all grade 1.
	if bs := inventory.Split(p, 1000, 20); bs[4].Count < 999.99 {
		t.Errorf("%+v", bs)
	}
	if bs := inventory.Split(p, 1000, 140); bs[0].Count < 990 {
		t.Errorf("%+v", bs)
	}
	// A lot whose mean sits on a grade's line has half each side of it.
	g3 := p.Length(70)
	bs := inventory.Split(p, 1000, g3)
	above := bs[0].Count + bs[1].Count + bs[2].Count
	if math.Abs(above-500) > 1e-6 {
		t.Errorf("%v above grade 3's line", above)
	}
}

func TestSplitByLength(t *testing.T) {
	m := find(t, "mussel")
	bs := inventory.Split(m, 1000, m.Market)
	if len(bs) != 2 || bs[0].Grade != "market" || math.Abs(bs[0].Count-500) > 1e-6 {
		t.Errorf("%+v", bs)
	}
	// The bigger half weighs more than the smaller.
	if !(bs[0].Kg > bs[1].Kg) {
		t.Errorf("%+v", bs)
	}
}
