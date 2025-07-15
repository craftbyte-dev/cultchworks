package costing_test

import (
	"errors"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/costing"
	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/stocking"
)

func prices(t *testing.T) costing.Prices {
	t.Helper()
	fh, err := os.Open("../../examples/costs.json")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	p, err := costing.Read(fh)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6*math.Max(1, math.Abs(want)) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

func bags(t *testing.T, key string, n int, mm float64) float64 {
	t.Helper()
	sp, err := species.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	p, err := stocking.For(sp, n, mm, 0)
	if err != nil {
		t.Fatal(err)
	}
	return float64(p.Bags)
}

var day = func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }

func TestABagYear(t *testing.T) {
	// a sixth of £6.80 over five years, the lease, and three quarters of an hour at £17.50
	near(t, "a bag-year", prices(t).PerBagYear(), 6.8/5+1.2+0.75*17.5)
}

// A lot left alone a whole year costs its seed and its bags for the year.
func TestAYearInBags(t *testing.T) {
	p := prices(t)
	l := farm.Lot{ID: "L", Species: "pacific", Area: "Bay", Placed: "2025-01-01", Count: 24000, Size: 20}
	c, err := costing.For(p, l, day("2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	b := bags(t, "pacific", 24000, 20)
	near(t, "seed", c.Seed, 24*14.5)
	near(t, "bag-years", c.BagYears, b*365/365.25)
	near(t, "gear", c.Gear, c.BagYears*p.PerBagYear())
	if c.Grading != 0 || c.Depuration != 0 {
		t.Errorf("%+v", c)
	}
	// On the day it went down it has held its bags one day.
	c, _ = costing.For(p, l, day("2025-01-01"))
	near(t, "one day", c.BagYears, b/365.25)
	// Before then it has cost nothing.
	if c, _ := costing.For(p, l, day("2024-12-31")); c != (costing.Cost{}) {
		t.Errorf("%+v", c)
	}
}

// A grade is charged on the count put through it, and the bags change with it.
func TestAGradeAndAHarvest(t *testing.T) {
	p := prices(t)
	l := farm.Lot{ID: "L", Species: "pacific", Area: "Bay", Placed: "2025-01-01", Count: 24000, Size: 20,
		Events: []farm.Event{
			{On: "2025-07-02", Kind: farm.Grade, Count: 20000, Size: 50},
			{On: "2025-07-02", Kind: farm.Loss, Count: 1000},
			{On: "2025-12-01", Kind: farm.Harvest, Count: 6000, Kg: 480},
		}}
	c, err := costing.For(p, l, day("2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	near(t, "grading", c.Grading, 24*2.4)
	near(t, "purifying", c.Depuration, 480*0.35)
	want := (bags(t, "pacific", 24000, 20)*182 + bags(t, "pacific", 19000, 50)*152 + bags(t, "pacific", 13000, 50)*31) / 365.25
	near(t, "bag-years", c.BagYears, want)
	// Each dozen alive or sold carries its share.
	s := l.On(day("2025-12-31"))
	near(t, "a dozen", costing.PerDozen(c, s), c.Total()/(19000.0/12))
	if costing.PerDozen(c, farm.State{}) != 0 {
		t.Error("a lot with nothing left has a cost a dozen")
	}
}

func TestMusselsTakeNoBags(t *testing.T) {
	l := farm.Lot{ID: "M", Species: "mussel", Area: "Line", Placed: "2025-01-01", Count: 500000, Size: 15}
	c, err := costing.For(prices(t), l, day("2025-06-30"))
	if err != nil || c.Gear != 0 || c.BagYears != 0 {
		t.Errorf("%v %+v", err, c)
	}
	near(t, "seed", c.Seed, 500*0.9)
}

func TestNoSeedPrice(t *testing.T) {
	p := prices(t)
	delete(p.Seed, "native")
	_, err := costing.For(p, farm.Lot{ID: "N", Species: "native", Placed: "2025-01-01", Count: 10, Size: 20}, day("2025-02-01"))
	if !errors.Is(err, costing.ErrNoSeedPrice) || !strings.Contains(err.Error(), "native oyster") {
		t.Errorf("%v", err)
	}
	if _, err := costing.For(p, farm.Lot{Species: "scallop"}, day("2025-02-01")); err == nil {
		t.Error("a lot of an unknown species was priced")
	}
}

func TestReadRefuses(t *testing.T) {
	for text, why := range map[string]string{
		`{"currency": "£", "bag_years": 5, "colour": "red"}`: "unknown field",
		`{"bag_years": 5}`:                                                           "no currency",
		`{"currency": "£", "bag_years": 0}`:                                          "bag_years is 0: a bag lasts 0.1 to 100 years",
		`{"currency": "£", "bag_years": 1e-310}`:                                     "bag_years is 1e-310",
		`{"currency": "£", "bag_years": 101}`:                                        "bag_years is 101",
		`{"currency": "£", "bag_years": 5, "hours_per_bag_year": 9000}`:              "a year has 8766 hours",
		`{"currency": "£", "bag_years": 5, "labour_per_hour": 2e9}`:                  "labour_per_hour is 2e+09: give 0 to 1e+09",
		`{"currency": "£", "bag_years": 5, "seed_per_thousand": {"pacific": 1e308}}`: "pacific is 1e+308",
		`{"currency": "£", "bag_years": 5, "bag": -1}`:                               "bag is -1",
		`{"currency": "£", "bag_years": 5, "seed_per_thousand": {"scallop": 3}}`:     "scallop",
		`{"currency": "£", "bag_years": 5, "seed_per_thousand": {"pacific": -3}}`:    "pacific is -3",
		`[1, 2]`: "the prices",
	} {
		_, err := costing.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v, wanted %q", text, err, why)
		}
	}
}

func TestAdd(t *testing.T) {
	a := costing.Cost{Seed: 1, Gear: 2, Grading: 3, Depuration: 4, BagYears: 5}
	b := costing.Cost{Seed: 10, Gear: 20, Grading: 30, Depuration: 40, BagYears: 50}
	got := a.Add(b)
	want := costing.Cost{Seed: 11, Gear: 22, Grading: 33, Depuration: 44, BagYears: 55}
	if got != want || got.Total() != a.Total()+b.Total() {
		t.Errorf("%+v", got)
	}
	if a.Add(costing.Cost{}) != a {
		t.Error("adding nothing changed the cost")
	}
}

// The bounds are prices a farm could pay: each end is taken.
func TestReadTakesTheBounds(t *testing.T) {
	for _, text := range []string{
		`{"currency": "£", "bag_years": 0.1, "bag": 1e9, "lease_per_bag_year": 1e9, "labour_per_hour": 1e9,
		  "hours_per_bag_year": 8766, "grading_per_thousand": 1e9, "depuration_per_kg": 1e9, "seed_per_thousand": {"pacific": 1e9}}`,
		`{"currency": "£", "bag_years": 100, "bag": 0, "seed_per_thousand": {"pacific": 0}}`,
	} {
		p, err := costing.Read(strings.NewReader(text))
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if v := p.PerBagYear(); math.IsInf(v, 0) || !(v >= 0) {
			t.Errorf("a bag-year costs %v", v)
		}
	}
}
