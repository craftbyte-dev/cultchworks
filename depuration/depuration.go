// Package depuration checks a batch of shellfish set to purify in a tank of clean,
// UV-treated seawater. The animals pump the water through and clear their guts of what
// they took in from the beds, but only when the water is warm and salt enough for them to
// feed, the tank is not overloaded, and the water is turned over fast enough to stay clean.
package depuration

import (
	"math"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Hours is the shortest cycle an approved system runs.
const Hours = 42

// Warmest is the warmest water a tank may run, degrees C: warmer, the animals stress and
// spawn and the bacteria grow back faster than they clear.
const Warmest = 20

// Load is the most shellfish a square metre of tray takes, kg, by group: a single layer
// of oysters or clams, mussels no deeper than 8 cm.
var Load = map[species.Group]float64{species.Oyster: 50, species.Mussel: 70, species.Clam: 50}

// Turnover is how many times an hour the tank's water must pass the UV lamps.
const Turnover = 1.0

// WaterPerKg is the least water each kg of shellfish needs in the tank, litres.
const WaterPerKg = 3.0

// Tank is a depuration tank.
type Tank struct {
	Litres   float64 // the water it holds
	TrayArea float64 // the area of its trays, square metres
	Flow     float64 // the water passing the UV lamps, litres an hour
}

// Batch is one load set to purify.
type Batch struct {
	Species  species.Species
	Kg       float64
	Temp     float64 // degrees C
	Salinity float64
	Start    time.Time
	// Hours is the cycle to run, at least the package's Hours.
	Hours float64
}

// Check is one condition a batch must meet: Have must lie from Least to Most.
type Check struct {
	Name        string
	Have        float64
	Least, Most float64
}

// OK says whether the check passed.
func (c Check) OK() bool { return c.Have >= c.Least-1e-9 && c.Have <= c.Most+1e-9 }

// The checks a batch is put through, in the order Checks gives them.
const (
	Temperature = "water temperature"
	Salinity    = "salinity"
	TrayLoad    = "load on the trays"
	Water       = "water to shellfish"
	UV          = "UV turnover"
	Cycle       = "cycle"
)

// Checks tests the batch in the tank against every condition. Temperature is in degrees C,
// tray load kg a square metre, water litres a kg, turnover times an hour, and cycle hours.
func Checks(t Tank, b Batch) []Check {
	none := math.Inf(1)
	return []Check{
		{Temperature, b.Temp, b.Species.Depurate, Warmest},
		{Salinity, b.Salinity, b.Species.DepurateSalinity, none},
		{TrayLoad, b.Kg / t.TrayArea, 0, Load[b.Species.Group]},
		{Water, t.Litres / b.Kg, WaterPerKg, none},
		{UV, t.Flow / t.Litres, Turnover, none},
		{Cycle, b.Hours, Hours, none},
	}
}

// Passes says whether every check passed.
func Passes(cs []Check) bool {
	for _, c := range cs {
		if !c.OK() {
			return false
		}
	}
	return true
}

// Most is the most kg the tank may purify of a species: the lesser of its tray load and
// its water.
func Most(t Tank, s species.Species) float64 {
	return min(Load[s.Group]*t.TrayArea, t.Litres/WaterPerKg)
}

// Ready is when the batch may come out.
func (b Batch) Ready() time.Time {
	return b.Start.Add(time.Duration(b.Hours * float64(time.Hour)))
}
