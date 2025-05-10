// Package shelf works out how long live shellfish keep out of the water. A bivalve shut
// in its shell lives on what it holds, and the warmer it is the faster it uses that up, so
// its life out of water shortens by a steady factor for each degree of warmth. Too cold
// and the shell gapes and the animal dies of chill; too warm and the bacteria in it grow.
package shelf

import (
	"math"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Base is the days a species keeps out of water at Reference, by key.
var Base = map[string]float64{"pacific": 12, "native": 10, "eastern": 14, "mussel": 6, "manila": 7}

// Reference is the temperature Base is given at, degrees C.
const Reference = 4.0

// Q10 is how many times faster the life is used for each 10 C warmer.
const Q10 = 2.5

// Coldest and Warmest bound the temperature they may be kept at, degrees C: under Coldest
// they take chill injury, over Warmest Vibrio grows in them.
const (
	Coldest = 2.0
	Warmest = 10.0
)

// Days is the days a species keeps out of water at a temperature.
func Days(s species.Species, temp float64) float64 {
	return Base[s.Key] * math.Pow(Q10, (Reference-temp)/10)
}

// Reading is a temperature held from a time to the next reading.
type Reading struct {
	At   time.Time
	Temp float64
}

// Used is the share of a species' life used over a run of readings, each temperature held
// until the next reading, and the last until the end. Above 1 the animals are past it.
func Used(s species.Species, rs []Reading, end time.Time) float64 {
	used := 0.0
	for i, r := range rs {
		next := end
		if i+1 < len(rs) {
			next = rs[i+1].At
		}
		if next.After(r.At) {
			used += next.Sub(r.At).Hours() / 24 / Days(s, r.Temp)
		}
	}
	return used
}

// Left is the days of life left at a temperature after a share has been used.
func Left(s species.Species, used, temp float64) float64 {
	return math.Max(0, 1-used) * Days(s, temp)
}
