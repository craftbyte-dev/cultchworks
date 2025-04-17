package oxygen_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/oxygen"
	"github.com/craftbyte-dev/cultchworks/species"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.4f, want %.4f", what, got, want)
	}
}

// Standard Methods' table for fresh water at one atmosphere.
func TestFreshWater(t *testing.T) {
	for temp, want := range map[float64]float64{0: 14.621, 10: 11.288, 20: 9.092, 25: 8.263, 30: 7.559} {
		near(t, "saturation", oxygen.Saturation(temp, 0, 1), want, 0.002)
	}
}

func TestSaltAndPressure(t *testing.T) {
	// Salt water holds less; colder holds more.
	fresh, sea := oxygen.Saturation(11, 0, 1), oxygen.Saturation(11, 31, 1)
	if !(sea < fresh*0.85 && sea > fresh*0.75) {
		t.Errorf("fresh %v sea %v", fresh, sea)
	}
	if !(oxygen.Saturation(8, 31, 1) > sea) {
		t.Error("colder water held less")
	}
	// Half the pressure, a bit under half the oxygen: the vapour takes its share.
	half := oxygen.Saturation(20, 0, 0.5)
	if !(half < 9.092/2 && half > 9.092/2*0.97) {
		t.Errorf("%v", half)
	}
	near(t, "1 atm through the correction", oxygen.Saturation(20, 0, 1+1e-12), 9.092, 0.002)
	near(t, "sea level", oxygen.Atmospheres(0), 1, 1e-12)
	near(t, "1500 m", oxygen.Atmospheres(1500)*oxygen.Hectopascals, 845.6, 0.5)
}

func TestDemand(t *testing.T) {
	near(t, "600 kg oysters at 15 C", oxygen.Demand(species.Oyster, 600, 15), 4800, 1e-9)
	near(t, "at 25 C", oxygen.Demand(species.Oyster, 600, 25), 9600, 1e-9)
	near(t, "at 5 C", oxygen.Demand(species.Oyster, 600, 5), 2400, 1e-9)
	near(t, "mussels", oxygen.Demand(species.Mussel, 1, 15), 15, 1e-12)
}

func TestSupplyAndStock(t *testing.T) {
	sat := oxygen.Saturation(11, 31, 1)
	supply := oxygen.Supply(45, sat, 5)
	near(t, "supply", supply, (sat-5)*2700, 1e-9)
	most := oxygen.MostStock(species.Oyster, 11, 45, sat, 5)
	// Stocked to the most, the tank settles at the floor.
	near(t, "steady at the most", oxygen.Steady(45, sat, oxygen.Demand(species.Oyster, most, 11)), 5, 1e-9)
	if oxygen.Supply(45, 4, 5) != 0 {
		t.Error("water under the floor brings oxygen")
	}
}
