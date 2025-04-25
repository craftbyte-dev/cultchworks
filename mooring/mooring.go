// Package mooring works out the pull a tidal current puts on a longline and the anchors
// that hold it. Each dropper is a rough cylinder in the stream: its drag grows with the
// square of the current. Across the line every dropper takes the full stream; along it,
// each sits in the wake of the one before and takes less.
package mooring

import (
	"math"
)

// Seawater is the density of seawater, kg a cubic metre, and Gravity in m/s2.
const (
	Seawater = 1025.0
	Gravity  = 9.80665
)

// Cd is the drag coefficient of a dropper of shellfish: a rough cylinder.
const Cd = 1.2

// Wake is the share of the stream each dropper passes on to the next along the line.
const Wake = 0.7

// Drag is the force of a current of m/s on an area of m2 at a drag coefficient, newtons.
func Drag(cd, area, speed float64) float64 { return 0.5 * Seawater * cd * area * speed * speed }

// Line is the droppers hanging from a longline in a current.
type Line struct {
	Droppers int
	Length   float64 // m
	Diameter float64 // the crop's width on the rope, m
	Speed    float64 // the current, m/s
	Along    bool    // the current runs along the line rather than across it
}

// Force is the current's pull on the whole line, newtons. Along the line each dropper's
// share of the stream falls by Wake, never below a tenth: turbulence refills a long wake.
func (l Line) Force() float64 {
	one := Drag(Cd, l.Length*l.Diameter, l.Speed)
	if !l.Along {
		return one * float64(l.Droppers)
	}
	total, share := 0.0, 1.0
	for range l.Droppers {
		total += one * share
		share = math.Max(0.1, share*Wake)
	}
	return total
}

// Anchor is a kind of anchor and what it holds a kg of its weight in air, newtons.
type Anchor struct {
	Key, Name string
	Holds     float64
}

// BlockFriction is the share of a block's weight in water the seabed holds it by.
const BlockFriction = 0.6

// Concrete is the density of a concrete block, kg a cubic metre.
const Concrete = 2400.0

// Anchors are the kinds a farm sets.
var Anchors = []Anchor{
	{"block", "concrete block", Gravity * (1 - Seawater/Concrete) * BlockFriction},
	{"embedment", "drag embedment anchor in sand", Gravity * 10},
}

// FindAnchor finds an anchor kind by key.
func FindAnchor(key string) (Anchor, bool) {
	for _, a := range Anchors {
		if a.Key == key {
			return a, true
		}
	}
	return Anchor{}, false
}

// Safety is the margin an anchor is sized by over the pull it takes.
const Safety = 2.0

// Mass is the kg of an anchor kind each end of the line needs: the line rides on two
// anchors, so each takes half the pull.
func (a Anchor) Mass(force float64) float64 { return force / 2 * Safety / a.Holds }

// Holding is the pull kg of the anchor holds, newtons.
func (a Anchor) Holding(kg float64) float64 { return kg * a.Holds }
