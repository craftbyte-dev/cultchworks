// Package spat plans a remote set: eyed larvae bought from a hatchery are let settle on
// bags of old shell (the cultch), and the spat that set are carried through the nursery.
// A share of the larvae set, a share of the spat die each day after, and the set is good
// when each shell carries a few spat but not so many they crowd.
package spat

import (
	"errors"
	"math"
)

// Plan is a remote set.
type Plan struct {
	Eyed    float64 // eyed larvae let into the tank
	SetRate float64 // the share that set
	Loss    float64 // the share of the spat that die each day after setting
	Bags    float64 // bags of cultch in the tank
	PerBag  float64 // shells in a bag
}

// Set is the spat that set.
func (p Plan) Set() float64 { return p.Eyed * p.SetRate }

// Alive is the spat still alive a number of days after setting.
func (p Plan) Alive(days int) float64 { return p.Set() * math.Pow(1-p.Loss, float64(days)) }

// PerShell is the spat set on each shell.
func (p Plan) PerShell() float64 { return p.Set() / (p.Bags * p.PerBag) }

// The spat a shell should carry: under Thin the set is wasted cultch, over Crowded the
// spat grow into each other and the clumps break badly.
const (
	Thin    = 3.0
	Crowded = 20.0
)

// EyedFor is the eyed larvae to buy for target spat alive days after setting.
func EyedFor(target, setRate, loss float64, days int) (float64, error) {
	if !(setRate > 0 && setRate <= 1) || !(loss >= 0 && loss < 1) {
		return 0, errors.New("the set rate must be above 0 and the daily loss under 1")
	}
	return target / (setRate * math.Pow(1-loss, float64(days))), nil
}

// BagsFor is the bags of cultch that carry the spat that set at the given spat a shell.
func BagsFor(set, perBag, perShell float64) float64 { return math.Ceil(set / (perBag * perShell)) }

// HalfLife is the days in which half the spat die at a daily loss.
func HalfLife(loss float64) float64 {
	if loss <= 0 {
		return math.Inf(1)
	}
	return math.Log(0.5) / math.Log(1-loss)
}
