// Package feed works out how much algae culture a hatchery adds to its tanks. Larvae are
// fed to a density of cells in the tank water that rises as they grow; spat are fed a
// share of their own weight in dry algae a day. Algae differ hugely in size, so a ration
// is reckoned in Isochrysis cells, and each culture counts by its dry weight against one.
package feed

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Alga is a cultured microalga.
type Alga struct {
	Key, Name string
	// Dry is the dry weight of a cell, picograms.
	Dry float64
}

// Iso is the dry weight of the Isochrysis cell a ration counts in.
const Iso = 19.0

// Equivalent is how many Isochrysis cells one cell of the alga counts as.
func (a Alga) Equivalent() float64 { return a.Dry / Iso }

var algae = []Alga{
	{"iso", "Isochrysis (T-Iso)", 19},
	{"pav", "Pavlova lutheri", 30},
	{"chaet", "Chaetoceros calcitrans", 10},
	{"muel", "Chaetoceros muelleri", 70},
	{"tetra", "Tetraselmis suecica", 200},
}

// Algae lists the algae by key.
func Algae() []Alga {
	out := append([]Alga(nil), algae...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Find finds an alga by key.
func Find(key string) (Alga, error) {
	for _, a := range algae {
		if strings.EqualFold(a.Key, strings.TrimSpace(key)) {
			return a, nil
		}
	}
	var keys []string
	for _, a := range Algae() {
		keys = append(keys, a.Key)
	}
	return Alga{}, fmt.Errorf("no alga %q: %s", key, strings.Join(keys, ", "))
}

// Density is the Isochrysis cells a microlitre larvae are fed to on a day after
// fertilisation: 20 while they are small D larvae, rising by 5 a day to 120 as they
// near settling.
func Density(day int) float64 {
	return math.Min(120, 20+5*math.Max(0, float64(day-3)))
}

// Culture is a culture on hand and the share of the ration it is to give.
type Culture struct {
	Alga  Alga
	Cells float64 // a millilitre of culture
	Share float64 // of the ration, by Isochrysis cells
}

// Dose is how much of one culture to add.
type Dose struct {
	Culture Culture
	Litres  float64
	Cells   float64 // the alga's own cells added
}

// ForLarvae is what to add to a tank of litres to bring it from residual Isochrysis
// cells a microlitre up to the density for the day.
func ForLarvae(litres float64, day int, residual float64, cs []Culture) []Dose {
	need := math.Max(0, Density(day)-residual) * litres * 1e6 // Isochrysis cells
	return doses(need, cs)
}

// DailyShare is the dry algae spat are fed a day, as a share of their live weight.
const DailyShare = 0.02

// ForSpat is what to add in a day for kg of live spat fed share of their weight.
func ForSpat(kg, share float64, cs []Culture) []Dose {
	need := kg * 1e3 * share * 1e12 / Iso // grams of dry algae as Isochrysis cells
	return doses(need, cs)
}

func doses(need float64, cs []Culture) []Dose {
	out := make([]Dose, len(cs))
	for i, c := range cs {
		cells := need * c.Share / c.Alga.Equivalent()
		out[i] = Dose{Culture: c, Cells: cells, Litres: cells / c.Cells / 1000}
	}
	return out
}
