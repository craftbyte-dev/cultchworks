package salinity_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/salinity"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.6f, want %.6f", what, got, want)
	}
}

func TestStandardSeawater(t *testing.T) {
	near(t, "S(1, 15 C, surface)", salinity.FromRatio(1, 15/1.00024, 0), 35, 1e-6)
	near(t, "S(42.914 mS/cm)", salinity.From(salinity.Standard, 15/1.00024, 0), 35, 1e-6)
}

// The check values UNESCO publishes with the scale, temperatures in IPTS-68.
func TestUNESCOCheckValues(t *testing.T) {
	for _, c := range []struct{ r, t68, p, s float64 }{
		{1, 15, 0, 35},
		{1.888091, 40, 10000, 40},
	} {
		near(t, "S", salinity.FromRatio(c.r, c.t68/1.00024, c.p), c.s, 2e-4)
	}
}

func TestBackAgain(t *testing.T) {
	for _, s := range []float64{2.5, 10, 20.5, 31, 35, 41.9} {
		for _, temp := range []float64{-1, 4, 11, 20, 34} {
			for _, p := range []float64{0, 5, 1000} {
				c := salinity.Conductivity(s, temp, p)
				near(t, "round trip", salinity.From(c, temp, p), s, 1e-9)
			}
		}
	}
	// Warmer water carries more current at the same salt.
	if !(salinity.Conductivity(31, 20, 0) > salinity.Conductivity(31, 10, 0)) {
		t.Error("conductivity fell with warmth")
	}
	near(t, "31 at 11 C", salinity.Conductivity(31, 11, 0), 35.007, 0.001)
}

func TestCheck(t *testing.T) {
	if err := salinity.Check(31, 11); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		s, t float64
		why  string
	}{{1.5, 11, "salinity 2 to 42"}, {43, 11, "not 43.00"}, {31, -3, "-2 C to 35 C"}, {31, math.NaN(), "not NaN"}} {
		if err := salinity.Check(c.s, c.t); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%v %v: %v", c.s, c.t, err)
		}
	}
}

func TestParseConductivity(t *testing.T) {
	// mS/m ends in S/m too, and must not be read as siemens a metre.
	for text, want := range map[string]float64{"45.2": 45.2, "45.2 mS/cm": 45.2, "45200uS/cm": 45.2, "45200µS/cm": 45.2,
		"4.52S/m": 45.2, "4520 mS/m": 45.2} {
		got, err := salinity.ParseConductivity(text)
		if err != nil || math.Abs(got-want) > 1e-9 {
			t.Errorf("%q: %v %v", text, got, err)
		}
	}
	for _, bad := range []string{"", "salty", "0", "-4mS/cm", "Inf", "45 ppt"} {
		if _, err := salinity.ParseConductivity(bad); err == nil {
			t.Errorf("%q was read", bad)
		}
	}
}
