// Package species holds the shellfish a farm grows and the figures the other packages
// lean on: how fast each grows and at what temperatures, its weight at a length, the size
// it is sold at, the salinity it stands, and the coldest water it may be purified in.
package species

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Group is the kind of animal, which sets how it is grown and graded.
type Group string

// The groups grown.
const (
	Oyster Group = "oyster"
	Mussel Group = "mussel"
	Clam   Group = "clam"
)

// Grade is a size an oyster is sold by: the lightest it may weigh, grams.
type Grade struct {
	Name string
	Min  float64
}

// Species is one shellfish.
type Species struct {
	Key, Name, Latin string
	Group            Group
	// LInf is the shell length growth closes on, mm, and K how fast it closes in a year
	// at Best: the von Bertalanffy curve.
	LInf, K float64
	// Growth stops below Low and above High and runs fastest at Best, degrees C.
	Low, Best, High float64
	// A and B give the whole weight in grams at a shell length in mm: A L^B.
	A, B float64
	// Market is the shortest shell length sold, mm.
	Market float64
	// SalinityLow and SalinityHigh bound the water it grows in, practical salinity.
	SalinityLow, SalinityHigh float64
	// Depurate is the coldest water it may be purified in, degrees C: colder, it stops
	// feeding and keeps what it holds.
	Depurate float64
	// DepurateSalinity is the freshest water it may be purified in: fresher, it closes up.
	DepurateSalinity float64
	// Spawns is the water it spawns in once it reaches, degrees C.
	Spawns float64
	// Its gonads ripen once the water has given Ripen degree days above RipenAbove, C,
	// counted from the new year: until then warm water does not set it spawning.
	Ripen, RipenAbove float64
	// Grades are the sizes it sells by, heaviest first; empty where it sells by length.
	Grades []Grade
}

var oysterGrades = []Grade{{"1", 110}, {"2", 85}, {"3", 70}, {"4", 50}}

var catalogue = []Species{
	{Key: "pacific", Name: "Pacific oyster", Latin: "Magallana gigas", Group: Oyster, LInf: 160, K: 0.85,
		Low: 8, Best: 20, High: 30, A: 0.0004, B: 2.8, Market: 75, SalinityLow: 12, SalinityHigh: 38,
		Depurate: 8, DepurateSalinity: 20.5, Spawns: 18, Ripen: 600, RipenAbove: 10.5, Grades: oysterGrades},
	{Key: "native", Name: "native oyster", Latin: "Ostrea edulis", Group: Oyster, LInf: 110, K: 0.45,
		Low: 6, Best: 17, High: 25, A: 0.0009, B: 2.6, Market: 70, SalinityLow: 24, SalinityHigh: 38,
		Depurate: 5, DepurateSalinity: 25, Spawns: 15, Ripen: 500, RipenAbove: 10,
		Grades: []Grade{{"1", 80}, {"2", 65}, {"3", 50}}},
	{Key: "eastern", Name: "eastern oyster", Latin: "Crassostrea virginica", Group: Oyster, LInf: 140, K: 0.7,
		Low: 10, Best: 24, High: 32, A: 0.0003, B: 2.85, Market: 76, SalinityLow: 8, SalinityHigh: 35,
		Depurate: 10, DepurateSalinity: 14, Spawns: 20, Ripen: 700, RipenAbove: 10, Grades: oysterGrades},
	{Key: "mussel", Name: "blue mussel", Latin: "Mytilus edulis", Group: Mussel, LInf: 80, K: 1.1,
		Low: 4, Best: 15, High: 24, A: 0.0001, B: 2.95, Market: 50, SalinityLow: 15, SalinityHigh: 38,
		Depurate: 5, DepurateSalinity: 19, Spawns: 10, Ripen: 700, RipenAbove: 5},
	{Key: "manila", Name: "Manila clam", Latin: "Ruditapes philippinarum", Group: Clam, LInf: 55, K: 0.6,
		Low: 8, Best: 20, High: 28, A: 0.0002, B: 3.0, Market: 35, SalinityLow: 20, SalinityHigh: 38,
		Depurate: 12, DepurateSalinity: 20.5, Spawns: 14, Ripen: 550, RipenAbove: 8},
}

// All lists the species by key.
func All() []Species {
	out := append([]Species(nil), catalogue...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Keys lists the species keys.
func Keys() []string {
	var out []string
	for _, s := range All() {
		out = append(out, s.Key)
	}
	return out
}

// Find finds a species by its key, its name or its Latin name.
func Find(name string) (Species, error) {
	n := strings.ToLower(strings.Join(strings.Fields(name), " "))
	for _, s := range catalogue {
		if n == s.Key || n == strings.ToLower(s.Name) || n == strings.ToLower(s.Latin) {
			return s, nil
		}
	}
	return Species{}, fmt.Errorf("no species %q; there are %s", name, strings.Join(Keys(), ", "))
}

// Weight is the whole weight at a shell length, grams for mm.
func (s Species) Weight(mm float64) float64 { return s.A * math.Pow(mm, s.B) }

// Length is the shell length at a whole weight, mm for grams.
func (s Species) Length(g float64) float64 { return math.Pow(g/s.A, 1/s.B) }

// GradeOf is the grade a whole weight sells as, and false for one under every grade or a
// species that sells by length.
func (s Species) GradeOf(g float64) (Grade, bool) {
	for _, gr := range s.Grades {
		if g >= gr.Min {
			return gr, true
		}
	}
	return Grade{}, false
}

// Rate is the share of its best growth rate the species grows at in water of a
// temperature: nothing outside Low and High, all of it at Best, and falling in a straight
// line either side.
func (s Species) Rate(c float64) float64 {
	switch {
	case !(c > s.Low && c < s.High):
		return 0
	case c <= s.Best:
		return (c - s.Low) / (s.Best - s.Low)
	}
	return (s.High - c) / (s.High - s.Best)
}
