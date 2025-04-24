package longline_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/longline"
	"github.com/craftbyte-dev/cultchworks/species"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestInWater(t *testing.T) {
	near(t, "a tonne of mussels", longline.InWater(species.Mussel, 1000), 1000*(1-1025.0/1350), 1e-9)
	// Oysters carry more shell, so a kilo of them pulls harder in the water.
	if !(longline.InWater(species.Oyster, 1) > longline.InWater(species.Mussel, 1)) {
		t.Error("oysters weigh less in water than mussels")
	}
	for g, d := range longline.Density {
		if !(d > longline.Seawater) {
			t.Errorf("%s floats", g)
		}
	}
}

func TestLift(t *testing.T) {
	near(t, "200 L", longline.Lift(200), 205-8, 1e-9)
	if longline.Lift(0) != 0 {
		t.Error("no buoy lifts")
	}
}

var line = longline.Line{Group: species.Mussel, Length: 100, Spacing: 0.5, Dropper: 6, Crop: 12, Buoy: 200}

func TestLine(t *testing.T) {
	if line.Droppers() != 201 {
		t.Errorf("%d", line.Droppers())
	}
	near(t, "harvest", line.Harvest(), 201*6*12, 1e-9)
	near(t, "load", line.Load(), 14472*(1-1025.0/1350), 1e-9)
	// 3484 kg in the water over 137.9 kg a buoy kept to 70%: 26 buoys.
	if line.Buoys() != 26 {
		t.Errorf("%d", line.Buoys())
	}
	// That many keep at least the reserve; one fewer does not.
	if s := line.Spare(line.Buoys()); s < longline.Reserve {
		t.Errorf("%v", s)
	}
	if s := line.Spare(line.Buoys() - 1); s >= longline.Reserve {
		t.Errorf("%v", s)
	}
	if s := line.Spare(10); s >= 0 {
		t.Errorf("ten buoys hold the line up: %v", s)
	}
}
