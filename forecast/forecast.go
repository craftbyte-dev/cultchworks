// Package forecast looks ahead at a farm's lots: each grows on from its last grading in
// the water it is expected to see, losing a steady share a year, and the forecast is the
// day it reaches the species' market length with what is left of it then.
package forecast

import (
	"errors"
	"math"
	"sort"
	"time"

	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/growth"
	"github.com/craftbyte-dev/cultchworks/species"
)

// Ready is a lot's forecast.
type Ready struct {
	Lot     farm.Lot
	Species species.Species
	Area    string
	Now     float64 // the length it has grown to on the day of the forecast, mm
	// Day is the day it reaches market length, zero if it does not within the forecast;
	// Count and Kg are what is left of it then.
	Day   time.Time
	Count float64
	Kg    float64
}

// Left is what remains of a count after a while at a yearly loss.
func Left(count, yearlyLoss float64, d time.Duration) float64 {
	return count * math.Pow(1-yearlyLoss, d.Hours()/24/365)
}

// For forecasts every lot alive on a day over the days that follow, in the order the lots
// reach market, those that do not last. A lot already at market length is ready on the day.
func For(f farm.Farm, w growth.Water, on time.Time, days int, yearlyLoss float64) ([]Ready, error) {
	if !(yearlyLoss >= 0 && yearlyLoss < 1) {
		return nil, errors.New("the yearly loss is a share from 0 to under 1")
	}
	var out []Ready
	for _, l := range f.Lots {
		if l.PlacedOn().After(on) {
			continue
		}
		s := l.On(on)
		sp, err := species.Find(l.Species)
		if err != nil || s.Alive < 1 {
			continue
		}
		span := int(on.Sub(s.Sized).Hours()/24) + days
		points, err := growth.Grow(sp, s.Size, s.Sized, w, span)
		if err != nil {
			return nil, err
		}
		r := Ready{Lot: l, Species: sp, Area: s.Area, Now: s.Size}
		for _, p := range points {
			if !p.Day.After(on) {
				r.Now = p.Length
			}
		}
		if p, err := growth.Reaches(points, sp.Market); err == nil {
			r.Day = p.Day
			if r.Day.Before(on) {
				r.Day = on
			}
			r.Count = Left(float64(s.Alive), yearlyLoss, r.Day.Sub(on))
			r.Kg = r.Count * sp.Weight(math.Max(p.Length, r.Now)) / 1000
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Day, out[j].Day
		switch {
		case a.IsZero() || b.IsZero():
			return !a.IsZero() && b.IsZero()
		}
		return a.Before(b)
	})
	return out, nil
}

// Month is the forecast harvest that comes ready in a month.
type Month struct {
	Start time.Time
	Lots  int
	Count float64
	Kg    float64
}

// Months gathers the lots that come ready by the month they do, in order.
func Months(rs []Ready) []Month {
	var out []Month
	for _, r := range rs {
		if r.Day.IsZero() {
			continue
		}
		m := time.Date(r.Day.Year(), r.Day.Month(), 1, 0, 0, 0, 0, time.UTC)
		if n := len(out); n == 0 || !out[n-1].Start.Equal(m) {
			out = append(out, Month{Start: m})
		}
		x := &out[len(out)-1]
		x.Lots++
		x.Count += r.Count
		x.Kg += r.Kg
	}
	return out
}
