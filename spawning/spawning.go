// Package spawning follows a season's sea temperatures to when a shellfish's gonads ripen
// and when the water then lets it spawn. Ripening is counted in degree days: each day's
// mean temperature above a species' threshold, summed from the new year. Once ripe, a run
// of days at or over its spawning temperature sets it off.
package spawning

import (
	"errors"
	"sort"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Day is one day's mean sea temperature, C.
type Day struct {
	Day time.Time
	C   float64
}

// Days puts daily means in date order.
func Days(daily map[time.Time]float64) []Day {
	out := make([]Day, 0, len(daily))
	for d, c := range daily {
		out = append(out, Day{d, c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out
}

// Run is the least number of days in a row the water must hold at the spawning
// temperature to set a ripe animal off.
const Run = 3

// Spell is a run of days warm enough to spawn in.
type Spell struct {
	From, To time.Time // the first and the last day
}

// Days is the spell's length in days.
func (s Spell) Days() int { return int(s.To.Sub(s.From).Hours()/24) + 1 }

// Season is what a season's water did for a species.
type Season struct {
	// DegreeDays is the total by each day, from the first day given.
	DegreeDays []float64
	// Ripe is the day the total reached the species' Ripen, zero if it never did.
	Ripe time.Time
	// Spells are the runs of spawning water from the day it was ripe.
	Spells []Spell
	// Missing counts the days with no mean between the first and the last, which give
	// no degree days and break a spell.
	Missing int
}

// ErrNoDays is given for a season with no days in it.
var ErrNoDays = errors.New("no days to follow")

// Follow follows a species through days in date order.
func Follow(s species.Species, days []Day) (Season, error) {
	if len(days) == 0 {
		return Season{}, ErrNoDays
	}
	var out Season
	total := 0.0
	var run []Day
	closeRun := func() {
		if len(run) >= Run {
			out.Spells = append(out.Spells, Spell{From: run[0].Day, To: run[len(run)-1].Day})
		}
		run = run[:0]
	}
	for i, d := range days {
		if i > 0 {
			gap := int(d.Day.Sub(days[i-1].Day).Hours()/24) - 1
			if gap > 0 {
				out.Missing += gap
				closeRun()
			}
		}
		total += max(d.C-s.RipenAbove, 0)
		out.DegreeDays = append(out.DegreeDays, total)
		if out.Ripe.IsZero() && total >= s.Ripen {
			out.Ripe = d.Day
		}
		if !out.Ripe.IsZero() && d.C >= s.Spawns {
			run = append(run, d)
		} else {
			closeRun()
		}
	}
	closeRun()
	return out, nil
}
