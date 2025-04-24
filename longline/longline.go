// Package longline sizes the floats on a longline: a headline held between two anchors,
// buoyed at the surface, with droppers of shellfish hanging from it. The crop weighs far
// less in the water than out of it, but it grows all season, so the buoys must carry the
// crop at harvest with something to spare for a swell pulling the line down.
package longline

import (
	"math"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Seawater is the density of seawater, kg a cubic metre.
const Seawater = 1025.0

// Density is the density of a live crop with the water in its shells, kg a cubic metre, by
// group: oysters and clams carry more shell than mussels.
var Density = map[species.Group]float64{species.Mussel: 1350, species.Oyster: 1700, species.Clam: 1600}

// InWater is what kg of crop weighs in seawater, kg.
func InWater(g species.Group, kg float64) float64 { return kg * (1 - Seawater/Density[g]) }

// BuoyMass is the mass of a plastic buoy a litre of its volume, kg.
const BuoyMass = 0.04

// Lift is what a buoy of litres holds up when just under, kg.
func Lift(litres float64) float64 { return litres/1000*Seawater - litres*BuoyMass }

// Reserve is the share of the buoys' lift held back for swell and fouling.
const Reserve = 0.3

// Line is a longline at harvest.
type Line struct {
	Group   species.Group
	Length  float64 // the headline, m
	Spacing float64 // between droppers, m
	Dropper float64 // the length of a dropper, m
	Crop    float64 // the crop on a metre of dropper, kg
	Buoy    float64 // the litres of a buoy
}

// Droppers is how many droppers the headline carries.
func (l Line) Droppers() int { return int(math.Floor(l.Length/l.Spacing)) + 1 }

// Harvest is the crop on the whole line, kg.
func (l Line) Harvest() float64 { return float64(l.Droppers()) * l.Dropper * l.Crop }

// Load is the crop's weight in the water, kg.
func (l Line) Load() float64 { return InWater(l.Group, l.Harvest()) }

// Buoys is the buoys the line needs to hold its load with the reserve kept back.
func (l Line) Buoys() int { return int(math.Ceil(l.Load() / (Lift(l.Buoy) * (1 - Reserve)))) }

// Spare is the share of the lift of n buoys not taken by the load: under Reserve the line
// rides too low, under zero it sinks.
func (l Line) Spare(n int) float64 { return 1 - l.Load()/(float64(n)*Lift(l.Buoy)) }
