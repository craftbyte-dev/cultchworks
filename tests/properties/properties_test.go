// Package properties_test holds the farm's physics to what it must do whatever the
// figures: more of a cause gives more or less of its effect, never the wrong way, and a
// round trip comes back where it started. Each check runs on many figures drawn from a
// fixed seed, so a failure can be run again.
package properties_test

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/forecast"
	"github.com/craftbyte-dev/cultchworks/growth"
	"github.com/craftbyte-dev/cultchworks/longline"
	"github.com/craftbyte-dev/cultchworks/mooring"
	"github.com/craftbyte-dev/cultchworks/oxygen"
	"github.com/craftbyte-dev/cultchworks/salinity"
	"github.com/craftbyte-dev/cultchworks/shelf"
	"github.com/craftbyte-dev/cultchworks/spat"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/stocking"
)

const trials = 2000

func between(r *rand.Rand, lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }

func pick(r *rand.Rand) species.Species {
	all := species.All()
	return all[r.Intn(len(all))]
}

// A conductivity read back through PSS-78 gives the salinity it came from, over the
// water a farm sees.
func TestSalinityRoundTrips(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for range trials {
		s, temp, dbar := between(r, 2, 42), between(r, -1, 30), between(r, 0, 50)
		ms := salinity.Conductivity(s, temp, dbar)
		if back := salinity.From(ms, temp, dbar); math.Abs(back-s) > 1e-6 {
			t.Fatalf("%v at %v C and %v dbar: %v mS/cm reads back %v", s, temp, dbar, ms, back)
		}
		// Saltier or warmer water conducts better.
		if salinity.Conductivity(s+0.5, temp, dbar) <= ms || salinity.Conductivity(s, temp+0.5, dbar) <= ms {
			t.Fatalf("conductivity falls with salt or warmth at %v, %v", s, temp)
		}
	}
}

// Warmer, saltier or thinner air water holds less oxygen.
func TestOxygenSaturationFalls(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for range trials {
		temp, sal, atm := between(r, 0, 30), between(r, 0, 40), between(r, 0.9, 1.1)
		o := oxygen.Saturation(temp, sal, atm)
		if !(o > 0) || oxygen.Saturation(temp+0.5, sal, atm) >= o || oxygen.Saturation(temp, sal+0.5, atm) >= o ||
			oxygen.Saturation(temp, sal, atm-0.01) >= o {
			t.Fatalf("saturation at %v C, %v, %v atm: %v", temp, sal, atm, o)
		}
		// A farm higher above the sea has thinner air over its tanks.
		h := between(r, 0, 500)
		if oxygen.Atmospheres(h+10) >= oxygen.Atmospheres(h) || math.Abs(oxygen.Atmospheres(0)-1) > 1e-12 {
			t.Fatalf("pressure at %v m", h)
		}
	}
}

// Shellfish breathe harder and keep less long the warmer they are, and a tank keeps
// fewer of them alive.
func TestWarmthCostsLife(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	for range trials {
		s := pick(r)
		temp := between(r, 0, 25)
		if shelf.Days(s, temp+0.5) >= shelf.Days(s, temp) {
			t.Fatalf("%s keeps longer at %v C than at %v", s.Key, temp+0.5, temp)
		}
		kg := between(r, 1, 2000)
		if oxygen.Demand(s.Group, kg, temp+0.5) <= oxygen.Demand(s.Group, kg, temp) {
			t.Fatalf("%s breathes less at %v C", s.Key, temp+0.5)
		}
		lpm, least := between(r, 5, 200), between(r, 3, 6)
		sat := oxygen.Saturation(temp, 30, 1)
		if least < sat && oxygen.MostStock(s.Group, temp+0.5, lpm, sat, least) > oxygen.MostStock(s.Group, temp, lpm, sat, least) {
			t.Fatalf("%s: a warmer tank keeps more", s.Key)
		}
	}
}

// A day's growth is never negative, is nothing outside the species' water, and never
// takes a shell past its largest; a lot grown longer is never shorter.
func TestGrowthOnlyAdds(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	for range trials {
		s := pick(r)
		mm, c := between(r, 1, s.LInf-1), between(r, -2, 35)
		g := growth.Day(s, mm, c) - mm
		if g < 0 || growth.Day(s, mm, c) >= s.LInf || (g > 0 && (c <= s.Low || c >= s.High)) {
			t.Fatalf("%s at %v mm in %v C grows %v", s.Key, mm, c, g)
		}
		// Growth slows as the shell closes on its largest.
		if g > 0 && growth.Day(s, mm+0.5, c)-(mm+0.5) >= g {
			t.Fatalf("%s grows faster at %v mm than at %v", s.Key, mm+0.5, mm)
		}
	}
	from := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	var y growth.Year
	for i := range y {
		y[i] = 8 + 10*math.Sin(math.Pi*float64(i)/11)
	}
	for _, s := range species.All() {
		points, err := growth.Grow(s, 10, from, y.On, 900)
		if err != nil {
			t.Fatal(err)
		}
		for i := 1; i < len(points); i++ {
			if points[i].Length < points[i-1].Length || points[i].Length >= s.LInf || points[i].Weight < points[i-1].Weight {
				t.Fatalf("%s on day %d: %v after %v", s.Key, i, points[i], points[i-1])
			}
		}
	}
}

// More oysters, or bigger ones, never need fewer bags.
func TestBagsGrowWithTheStock(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	for range trials {
		s := pick(r)
		if s.Group != species.Oyster {
			continue
		}
		n, mm := 1+r.Intn(500000), between(r, 5, s.LInf*0.9)
		a, err := stocking.For(s, n, mm, 0)
		if err != nil {
			t.Fatal(err)
		}
		more, _ := stocking.For(s, n+1000, mm, 0)
		if more.Bags < a.Bags || a.Bags < 1 || a.Bags*a.PerBag < n {
			t.Fatalf("%s: %d at %v mm in %d bags of %d; %d more take %d", s.Key, n, mm, a.Bags, a.PerBag, 1000, more.Bags)
		}
	}
}

// What a buoy lifts and a line weighs in water rise with their size; drag rises with the
// current; a stock thins with time and with a harder loss.
func TestTheGearAndTheStock(t *testing.T) {
	r := rand.New(rand.NewSource(6))
	for range trials {
		l := between(r, 5, 2000)
		if longline.Lift(l+10) <= longline.Lift(l) {
			t.Fatalf("a %v l buoy lifts more than one 10 l bigger", l)
		}
		g := pick(r).Group
		kg := between(r, 1, 5000)
		if w := longline.InWater(g, kg); !(w > 0 && w < kg) {
			t.Fatalf("%v kg of %s weigh %v in water", kg, g, w)
		}
		cd, area, v := between(r, 0.5, 2), between(r, 0.1, 50), between(r, 0, 2)
		if mooring.Drag(cd, area, v+0.1) <= mooring.Drag(cd, area, v) {
			t.Fatalf("drag at %v m/s", v)
		}
		// A yearly loss, as a share, thins a stock with time and the harder it is.
		n, loss, d := between(r, 1, 1e6), between(r, 0, 0.9), time.Duration(between(r, 1, 1000))*time.Hour*24
		left := forecast.Left(n, loss, d)
		if left > n || forecast.Left(n, loss, d+24*time.Hour) > left || forecast.Left(n, loss+0.05, d) > left {
			t.Fatalf("%v at %v a year over %v leave %v", n, loss, d, left)
		}
		// A daily loss, as a share, halves the spat sooner the harder it is.
		rate := between(r, 0.001, 0.5)
		if h := spat.HalfLife(rate); !(h > 0) || spat.HalfLife(rate+0.005) >= h {
			t.Fatalf("a half life of %v at %v a day", h, rate)
		}
	}
}
