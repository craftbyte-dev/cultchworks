// Package costing prices what a lot has cost to grow up to a day: its seed, the bags and
// foreshore it has taken, the hours spent turning them, the grading and the purifying of
// what was harvested. Bags are counted as the stocking plan would hold the lot at each
// grade, and charged by the year they are held.
package costing

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/stocking"
)

// Prices are a farm's costs, in its currency.
type Prices struct {
	Currency string `json:"currency"`
	// Seed is the price of a thousand seed, by species.
	Seed map[string]float64 `json:"seed_per_thousand"`
	// Bag is the price of a mesh bag, which lasts BagYears.
	Bag      float64 `json:"bag"`
	BagYears float64 `json:"bag_years"`
	// Lease is the foreshore and trestle space a bag takes, a year.
	Lease float64 `json:"lease_per_bag_year"`
	// Labour is an hour's wage, and BagHours the hours a bag takes a year to turn and
	// clean.
	Labour   float64 `json:"labour_per_hour"`
	BagHours float64 `json:"hours_per_bag_year"`
	// Grading is the cost of putting a thousand through the grader.
	Grading float64 `json:"grading_per_thousand"`
	// Depuration is the cost of purifying a kg of harvest.
	Depuration float64 `json:"depuration_per_kg"`
}

// MaxPrice is the most any one price may be.
const MaxPrice = 1e9

// A bag lasts from BagYearsLeast to BagYearsMost, and takes at most HoursInAYear a year.
const (
	BagYearsLeast = 0.1
	BagYearsMost  = 100
	HoursInAYear  = 8766
)

// Read reads prices, refusing a key it does not know, a price under nothing or over
// MaxPrice, and a bag that lasts or takes longer than a bag can.
func Read(r io.Reader) (Prices, error) {
	dec := json.NewDecoder(io.LimitReader(r, 1<<20))
	dec.DisallowUnknownFields()
	var p Prices
	if err := dec.Decode(&p); err != nil {
		return Prices{}, fmt.Errorf("the prices: %w", err)
	}
	if p.Currency == "" {
		return Prices{}, errors.New("the prices give no currency")
	}
	if !(p.BagYears >= BagYearsLeast && p.BagYears <= BagYearsMost) {
		return Prices{}, fmt.Errorf("bag_years is %v: a bag lasts %v to %v years", p.BagYears, BagYearsLeast, BagYearsMost)
	}
	if !(p.BagHours <= HoursInAYear) {
		return Prices{}, fmt.Errorf("hours_per_bag_year is %v: a year has %d hours", p.BagHours, HoursInAYear)
	}
	for name, v := range map[string]float64{"bag": p.Bag, "lease_per_bag_year": p.Lease, "labour_per_hour": p.Labour,
		"hours_per_bag_year": p.BagHours, "grading_per_thousand": p.Grading, "depuration_per_kg": p.Depuration} {
		if !(v >= 0 && v <= MaxPrice) {
			return Prices{}, fmt.Errorf("%s is %v: give 0 to %v", name, v, MaxPrice)
		}
	}
	keys := make([]string, 0, len(p.Seed))
	for k := range p.Seed {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, err := species.Find(k); err != nil {
			return Prices{}, fmt.Errorf("seed_per_thousand: %w", err)
		}
		if v := p.Seed[k]; !(v >= 0 && v <= MaxPrice) {
			return Prices{}, fmt.Errorf("seed_per_thousand %s is %v: give 0 to %v", k, v, MaxPrice)
		}
	}
	return p, nil
}

// PerBagYear is what holding one bag for a year costs: its share of the bag, its space
// and the hours on it.
func (p Prices) PerBagYear() float64 { return p.Bag/p.BagYears + p.Lease + p.BagHours*p.Labour }

// Cost is what a lot has cost.
type Cost struct {
	Seed, Gear, Grading, Depuration float64
	// BagYears is the bags held, by the year.
	BagYears float64
}

// Total is the whole cost.
func (c Cost) Total() float64 { return c.Seed + c.Gear + c.Grading + c.Depuration }

// Add is the two costs together.
func (c Cost) Add(o Cost) Cost {
	return Cost{Seed: c.Seed + o.Seed, Gear: c.Gear + o.Gear, Grading: c.Grading + o.Grading,
		Depuration: c.Depuration + o.Depuration, BagYears: c.BagYears + o.BagYears}
}

// ErrNoSeedPrice is given for a lot whose species has no seed price.
var ErrNoSeedPrice = errors.New("no seed price")

// For prices a lot up to the end of a day. Lots that are not oysters are not grown in
// bags and take no gear.
func For(p Prices, l farm.Lot, on time.Time) (Cost, error) {
	sp, err := species.Find(l.Species)
	if err != nil {
		return Cost{}, err
	}
	seed, ok := p.Seed[sp.Key]
	if !ok {
		return Cost{}, fmt.Errorf("%s: %w for %s", l.ID, ErrNoSeedPrice, sp.Name)
	}
	c := Cost{Seed: float64(l.Count) / 1000 * seed}
	held := func(from, to time.Time, s farm.State) {
		if sp.Group != species.Oyster || s.Alive < 1 || !to.After(from) {
			return
		}
		plan, err := stocking.For(sp, s.Alive, s.Size, 0)
		if err != nil {
			return
		}
		c.BagYears += float64(plan.Bags) * to.Sub(from).Hours() / 24 / 365.25
	}
	// Walk the events in order, holding the bags the state before each one needs.
	start := l.PlacedOn()
	end := on.AddDate(0, 0, 1)
	if !end.After(start) {
		return Cost{}, nil
	}
	state := farm.State{Area: l.Area, Alive: l.Count, Size: l.Size}
	at := start
	for i, e := range l.Events {
		d := e.Day()
		if d.After(on) {
			break
		}
		held(at, d, state)
		before := state.Alive
		// the state after this event and those before it, so two on a day each count
		upto := l
		upto.Events = l.Events[:i+1]
		next := upto.On(d)
		switch e.Kind {
		case farm.Grade:
			c.Grading += float64(before) / 1000 * p.Grading
		case farm.Harvest:
			c.Depuration += e.Kg * p.Depuration
		}
		state, at = next, d
	}
	held(at, end, state)
	c.Gear = c.BagYears * p.PerBagYear()
	return c, nil
}

// PerDozen is the cost of each dozen a lot gave or still holds; zero for none.
func PerDozen(c Cost, s farm.State) float64 {
	n := s.Alive + s.Harvested
	if n < 1 {
		return 0
	}
	return c.Total() / (float64(n) / 12)
}
