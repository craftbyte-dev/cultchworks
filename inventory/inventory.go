// Package inventory counts the stock on a farm by the grades it will sell at. A lot
// graded to a mean length is not all that length: shell lengths spread around the mean,
// so a lot near a grade's line has some animals each side of it. The spread is taken as
// normal with a set share of the mean as its standard deviation.
package inventory

import (
	"math"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Spread is the standard deviation of shell length as a share of the mean.
const Spread = 0.15

// Undersize names the animals under the lightest grade.
const Undersize = "under"

// Band is the part of a lot in one grade.
type Band struct {
	Grade string
	Count float64
	Kg    float64
}

// cdf is the normal distribution's share under x.
func cdf(x, mean, sd float64) float64 { return 0.5 * math.Erfc(-(x-mean)/(sd*math.Sqrt2)) }

// weightBetween is the mean weight, kg, an animal adds from lengths lo to hi: the
// species' weight at a length against the normal density, by Simpson's rule, since the
// power has no closed form against the normal. Lengths under zero are left out, which at
// this spread is far less than a gram in a million.
func weightBetween(s species.Species, lo, hi, mean, sd float64) float64 {
	lo, hi = math.Max(lo, 0), math.Min(hi, mean+6*sd)
	if !(hi > lo) {
		return 0
	}
	const n = 200
	h := (hi - lo) / n
	f := func(x float64) float64 {
		z := (x - mean) / sd
		return s.Weight(x) * math.Exp(-z*z/2) / (sd * math.Sqrt(2*math.Pi))
	}
	sum := f(lo) + f(hi)
	for i := 1; i < n; i++ {
		w := 2.0
		if i%2 == 1 {
			w = 4
		}
		sum += w * f(lo+float64(i)*h)
	}
	return sum * h / 3 / 1000
}

// Split shares a count at a mean length out over the species' grades, heaviest first,
// with the undersize last. A species sold by length has one band: the share at or over
// its market length, and the undersize.
func Split(s species.Species, count int, meanMM float64) []Band {
	sd := meanMM * Spread
	n := float64(count)
	var cuts []float64 // lengths, heaviest grade first
	var names []string
	if len(s.Grades) == 0 {
		cuts, names = []float64{s.Market}, []string{"market"}
	}
	for _, g := range s.Grades {
		cuts = append(cuts, s.Length(g.Min))
		names = append(names, g.Name)
	}
	var out []Band
	top := math.Inf(1)
	for i, cut := range cuts {
		share := 1 - cdf(cut, meanMM, sd)
		if !math.IsInf(top, 1) {
			share = cdf(top, meanMM, sd) - cdf(cut, meanMM, sd)
		}
		out = append(out, Band{Grade: names[i], Count: n * share, Kg: n * weightBetween(s, cut, top, meanMM, sd)})
		top = cut
	}
	out = append(out, Band{Grade: Undersize, Count: n * cdf(top, meanMM, sd),
		Kg: n * weightBetween(s, 0, top, meanMM, sd)})
	return out
}
