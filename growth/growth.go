// Package growth grows shellfish through the year. Shell length follows the von
// Bertalanffy curve, closing on the species' largest length by a share a year, and the
// share is scaled by how well the water's temperature suits the species that day.
package growth

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Year is the mean water temperature of each month, January first, degrees C.
type Year [12]float64

// On is the water on a day, drawn in a straight line between the middles of the months.
func (y Year) On(t time.Time) float64 {
	_, m, d := t.Date()
	days := float64(daysIn(t.Year(), m))
	pos := float64(d-1) + 0.5 // days from the start of the month to the middle of the day
	mid := days / 2
	i := int(m) - 1
	if pos >= mid {
		next := (i + 1) % 12
		nextDays := float64(daysIn(t.Year(), m+1))
		frac := (pos - mid) / (days - mid + nextDays/2)
		return y[i] + (y[next]-y[i])*frac
	}
	prev := (i + 11) % 12
	prevDays := float64(daysIn(t.Year(), m-1))
	frac := (pos + prevDays/2) / (prevDays/2 + mid)
	return y[prev] + (y[i]-y[prev])*frac
}

func daysIn(year int, m time.Month) int {
	return time.Date(year, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// Check refuses a year whose months are not sea water a shellfish could live in.
func (y Year) Check() error {
	for i, c := range y {
		if !(c >= -2 && c <= 35) {
			return fmt.Errorf("month %d at %v C is not sea water that holds shellfish", i+1, c)
		}
	}
	return nil
}

// Day grows a shell of a length, mm, through one day of water at a temperature.
func Day(s species.Species, mm, c float64) float64 {
	k := s.K * s.Rate(c) / 365
	// Water it does not grow in leaves the shell as it was, not a hair shorter from the
	// rounding of the curve.
	if mm >= s.LInf || !(k > 0) {
		return mm
	}
	// Water a hair inside the edges of its range gives a day's growth too small for a
	// float: the curve then rounds back through LInf to a hair under where it began.
	return max(mm, s.LInf-(s.LInf-mm)*math.Exp(-k))
}

// Point is a shell's size on a day of its growing.
type Point struct {
	Day    time.Time
	Length float64 // mm
	Weight float64 // g
	Water  float64 // C that day
}

// MaxDays is the longest stretch grown.
const MaxDays = 3660

// Water gives the sea's temperature on a day, degrees C.
type Water func(day time.Time) float64

// Logged is water from the daily means of a log where it has the day, and from the
// months of a year where it does not.
func Logged(daily map[time.Time]float64, y Year) Water {
	return func(day time.Time) float64 {
		key := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
		if c, ok := daily[key]; ok {
			return c
		}
		return y.On(day)
	}
}

// Grow grows a shell day by day from a length on a day, and gives its size at the start
// of each day after it, the first day included.
func Grow(s species.Species, mm float64, from time.Time, w Water, days int) ([]Point, error) {
	if !(mm > 0 && mm < s.LInf) {
		return nil, fmt.Errorf("a %s starts above 0 and under %v mm", s.Name, s.LInf)
	}
	if days < 1 || days > MaxDays {
		return nil, fmt.Errorf("grow for 1 to %d days", MaxDays)
	}
	out := make([]Point, 0, days+1)
	t := from
	for i := 0; i <= days; i++ {
		c := w(t)
		out = append(out, Point{Day: t, Length: mm, Weight: s.Weight(mm), Water: c})
		mm = Day(s, mm, c)
		t = t.AddDate(0, 0, 1)
	}
	return out, nil
}

// ErrNever is the answer for a size a curve does not reach.
var ErrNever = errors.New("not reached")

// Reaches is the first point at or past a length, mm.
func Reaches(points []Point, mm float64) (Point, error) {
	for _, p := range points {
		if p.Length >= mm {
			return p, nil
		}
	}
	return Point{}, ErrNever
}
