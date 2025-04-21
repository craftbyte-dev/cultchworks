package spat_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/spat"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

var plan = spat.Plan{Eyed: 2e6, SetRate: 0.3, Loss: 0.01, Bags: 40, PerBag: 250}

func TestPlan(t *testing.T) {
	near(t, "set", plan.Set(), 600000, 1e-6)
	near(t, "alive at setting", plan.Alive(0), 600000, 1e-6)
	near(t, "alive after 30 days", plan.Alive(30), 600000*math.Pow(0.99, 30), 1e-6)
	near(t, "per shell", plan.PerShell(), 60, 1e-9)
	if !(plan.Alive(60) < plan.Alive(30)) {
		t.Error("spat came back to life")
	}
}

func TestEyedFor(t *testing.T) {
	n, err := spat.EyedFor(400000, 0.3, 0.01, 30)
	if err != nil {
		t.Fatal(err)
	}
	// Buying that many leaves the target alive.
	p := spat.Plan{Eyed: n, SetRate: 0.3, Loss: 0.01}
	near(t, "round trip", p.Alive(30), 400000, 1e-6)
	for _, bad := range [][2]float64{{0, 0.01}, {1.2, 0.01}, {0.3, 1}, {0.3, -0.1}} {
		if _, err := spat.EyedFor(1, bad[0], bad[1], 10); err == nil {
			t.Errorf("%v was taken", bad)
		}
	}
}

func TestBagsAndHalfLife(t *testing.T) {
	if b := spat.BagsFor(600000, 250, 10); b != 240 {
		t.Errorf("%v", b)
	}
	// A part bag is still a bag.
	if b := spat.BagsFor(600001, 250, 10); b != 241 {
		t.Errorf("%v", b)
	}
	near(t, "half life at 1%", spat.HalfLife(0.01), 68.97, 0.01)
	if !math.IsInf(spat.HalfLife(0), 1) {
		t.Error("spat that never die have a half life")
	}
}
