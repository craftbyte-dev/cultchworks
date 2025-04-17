// Package oxygen works out how much oxygen seawater holds and how much a tank of shellfish
// takes out of it. Saturation follows Benson and Krause (1984) as Standard Methods gives
// it, with the salinity term and the correction for air pressure; the shellfish's demand is
// an estimate per kg that doubles with each 10 C of warmth.
package oxygen

import (
	"math"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Saturation is the oxygen water holds in equilibrium with air, mg/L, at a temperature in
// degrees C, a practical salinity, and an air pressure in standard atmospheres.
func Saturation(temp, salinity, atm float64) float64 {
	k := temp + 273.15
	ln := -139.34411 + 1.575701e5/k - 6.642308e7/(k*k) + 1.243800e10/(k*k*k) - 8.621949e11/(k*k*k*k)
	ln -= salinity * (1.7674e-2 - 10.754/k + 2140.7/(k*k))
	c := math.Exp(ln)
	if atm == 1 {
		return c
	}
	// The vapour pressure of water and the second virial coefficient of oxygen.
	wv := math.Exp(11.8571 - 3840.70/k - 216961/(k*k))
	theta := 0.000975 - 1.426e-5*temp + 6.436e-8*temp*temp
	return c * atm * (1 - wv/atm) * (1 - theta*atm) / ((1 - wv) * (1 - theta))
}

// Atmospheres is the air pressure at a height above the sea, metres, in standard
// atmospheres, by the standard atmosphere's lapse.
func Atmospheres(metres float64) float64 {
	return math.Pow(1-2.25577e-5*metres, 5.25588)
}

// Hectopascals is a standard atmosphere in hPa.
const Hectopascals = 1013.25

// Rate is the oxygen a kg of live shellfish takes in an hour at 15 C, mg, by group:
// mussels carry more flesh to the kg of shell than oysters or clams.
var Rate = map[species.Group]float64{species.Oyster: 8, species.Mussel: 15, species.Clam: 8}

// Q10 is how many times faster the shellfish breathe for each 10 C warmer.
const Q10 = 2.0

// Demand is the oxygen kg of shellfish of a group take in an hour at a temperature, mg.
func Demand(g species.Group, kg, temp float64) float64 {
	return Rate[g] * kg * math.Pow(Q10, (temp-15)/10)
}

// Supply is the oxygen an hour that fresh saturated water flowing in at litres a minute
// brings, mg, if the tank is held at least mg/L.
func Supply(lpm, saturation, least float64) float64 {
	return math.Max(0, saturation-least) * lpm * 60
}

// Steady is the oxygen a well mixed tank settles at, mg/L: what flows in less what the
// stock takes, spread over the water passing through.
func Steady(lpm, saturation, demand float64) float64 {
	return saturation - demand/(lpm*60)
}

// MostStock is the most kg of a group the flow keeps at least mg/L.
func MostStock(g species.Group, temp, lpm, saturation, least float64) float64 {
	return Supply(lpm, saturation, least) / Demand(g, 1, temp)
}
