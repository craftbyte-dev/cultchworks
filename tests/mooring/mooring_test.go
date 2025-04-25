package mooring_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/mooring"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestDrag(t *testing.T) {
	near(t, "a square metre at a metre a second", mooring.Drag(1, 1, 1), 512.5, 1e-9)
	// Twice the current, four times the pull.
	near(t, "squared", mooring.Drag(1.2, 1.2, 1)/mooring.Drag(1.2, 1.2, 0.5), 4, 1e-12)
}

var across = mooring.Line{Droppers: 201, Length: 6, Diameter: 0.2, Speed: 0.5}

func TestForce(t *testing.T) {
	one := mooring.Drag(mooring.Cd, 1.2, 0.5)
	near(t, "across", across.Force(), 201*one, 1e-6)
	along := across
	along.Along = true
	// The first few droppers take most of it; past the wake floor each takes a tenth.
	want := 0.0
	share := 1.0
	for range 201 {
		want += one * share
		share = math.Max(0.1, share*0.7)
	}
	near(t, "along", along.Force(), want, 1e-6)
	if !(along.Force() < across.Force()/4) {
		t.Errorf("along %v across %v", along.Force(), across.Force())
	}
	one1 := along
	one1.Droppers = 1
	near(t, "a single dropper is the same either way", one1.Force(), one, 1e-9)
}

func TestAnchors(t *testing.T) {
	block, ok := mooring.FindAnchor("block")
	if !ok {
		t.Fatal("no block")
	}
	near(t, "a kg of block holds", block.Holds, 9.80665*(1-1025.0/2400)*0.6, 1e-12)
	f := across.Force()
	m := block.Mass(f)
	// Each end holds half the pull twice over.
	near(t, "holding", block.Holding(m), f, 1e-6)
	emb, _ := mooring.FindAnchor("embedment")
	if !(emb.Mass(f) < m/10) {
		t.Errorf("an embedment anchor %v against a block %v", emb.Mass(f), m)
	}
	if _, ok := mooring.FindAnchor("grapnel"); ok {
		t.Error("found a grapnel")
	}
}
