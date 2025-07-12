package growth_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/growth"
	"github.com/craftbyte-dev/cultchworks/species"
)

// curve is a day's growth worked straight off the curve, with nothing to hold it.
func curve(s species.Species, mm, c float64) float64 {
	return s.LInf - (s.LInf-mm)*math.Exp(-s.K*s.Rate(c)/365)
}

// edges are water temperatures a few places inside each end of a species' range, where
// a day's growth is too small for a float, then a spread across the range.
func edges(s species.Species) []float64 {
	var out []float64
	lo, hi := s.Low, s.High
	for range 8 {
		lo, hi = math.Nextafter(lo, s.High), math.Nextafter(hi, s.Low)
		out = append(out, lo, hi)
	}
	for c := s.Low + 0.25; c < s.High; c += 0.25 {
		out = append(out, c)
	}
	return out
}

// A day never leaves a shell shorter. The sweep must meet days where the bare curve
// would have shrunk the shell, or it tests nothing.
func TestADayNeverShrinksAShell(t *testing.T) {
	shrinks, days := 0, 0
	for _, s := range species.All() {
		for _, c := range edges(s) {
			if !(s.Rate(c) > 0) {
				t.Fatalf("%s grows nothing at %v C", s.Key, c)
			}
			for mm := s.LInf * 0.01; mm < s.LInf; mm += s.LInf * 0.0007 {
				days++
				if curve(s, mm, c) < mm {
					shrinks++
				}
				if got := growth.Day(s, mm, c); got < mm || got > s.LInf {
					t.Fatalf("%s at %v mm in %v C: %v", s.Key, mm, c, got)
				}
			}
		}
	}
	if days < 100000 {
		t.Errorf("only %d days swept", days)
	}
	if shrinks == 0 {
		t.Errorf("the bare curve shrank no shell in %d days: the sweep misses what it guards", days)
	}
	t.Logf("the bare curve shrank %d of %d", shrinks, days)
}

// Away from the edges a day is the curve itself.
func TestADayIsTheCurve(t *testing.T) {
	s, err := species.Find("pacific")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []float64{9, 12, 16, 20, 24} {
		for _, mm := range []float64{5, 30, 55.55881037959791, 80, 150} {
			want := curve(s, mm, c)
			if got := growth.Day(s, mm, c); math.Abs(got-want) > 1e-12 || !(got > mm) {
				t.Errorf("%v mm in %v C: %v, not %v", mm, c, got, want)
			}
		}
	}
	// The day the property suite caught on arm64: water a hair over 8 C.
	if got := growth.Day(s, 55.55881037959791, 8.000000000000005); got != 55.55881037959791 {
		t.Errorf("%v", got)
	}
}
