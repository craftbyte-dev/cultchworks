package costing_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/costing"
	"github.com/craftbyte-dev/cultchworks/farm"
)

// finite says whether every part of a cost is a number at or above nothing.
func finite(c costing.Cost) bool {
	for _, v := range []float64{c.Seed, c.Gear, c.Grading, c.Depuration, c.BagYears, c.Total()} {
		if !(v >= 0) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// FuzzRead reads any text as prices. Prices it takes must cost every lot of the example
// farm in numbers: nothing infinite, nothing under nothing, nothing that is not a number.
func FuzzRead(f *testing.F) {
	fh, err := os.Open("../../examples/saltings.json")
	if err != nil {
		f.Fatal(err)
	}
	rec, err := farm.Read(fh)
	fh.Close()
	if err != nil {
		f.Fatal(err)
	}
	if data, err := os.ReadFile("../../examples/costs.json"); err == nil {
		f.Add(string(data))
	}
	f.Add(`{"currency": "$", "bag": 1, "bag_years": 1e-310, "seed_per_thousand": {"pacific": 1}}`)
	f.Add(`{"currency": "$", "bag_years": 5, "labour_per_hour": 1e308, "hours_per_bag_year": 1e308}`)
	f.Add(`{"currency": "$", "bag_years": 5, "seed_per_thousand": {"pacific": 1e308, "native": -1}}`)
	f.Add(`{"currency": "$", "bag_years": 5, "grading_per_thousand": 1e300, "depuration_per_kg": 1e300}`)
	on := day("2025-03-31")
	f.Fuzz(func(t *testing.T, text string) {
		p, err := costing.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		if v := p.PerBagYear(); !(v >= 0) || math.IsInf(v, 0) {
			t.Fatalf("a bag-year costs %v", v)
		}
		for _, l := range rec.Lots {
			c, err := costing.For(p, l, on)
			if err != nil {
				continue
			}
			if !finite(c) {
				t.Fatalf("%s costs %+v", l.ID, c)
			}
			if v := costing.PerDozen(c, l.On(on)); !(v >= 0) || math.IsInf(v, 0) {
				t.Fatalf("a dozen of %s costs %v", l.ID, v)
			}
		}
	})
}
