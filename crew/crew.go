// Package crew plans the hours a farm's crew spends: grading in the shed, where the
// slower of the machine and the hands feeding it sets the pace, and turning bags on the
// trestles, which can only be done while the tide is out.
package crew

import (
	"math"
	"time"
)

// Shed is a grading run.
type Shed struct {
	Oysters float64 // to grade
	Machine float64 // the grader's pace, oysters an hour
	People  int     // feeding the grader and bagging what comes off it
	Rate    float64 // the oysters an hour one person handles
}

// Pace is the oysters graded an hour: the slower of the machine and the crew.
func (s Shed) Pace() float64 { return math.Min(s.Machine, float64(s.People)*s.Rate) }

// Hours is the hours the run takes.
func (s Shed) Hours() float64 { return s.Oysters / s.Pace() }

// MachineBound says whether the machine, not the crew, sets the pace.
func (s Shed) MachineBound() bool { return s.Machine <= float64(s.People)*s.Rate }

// Idle is the share of the time the slower side keeps the faster waiting.
func (s Shed) Idle() float64 {
	hands := float64(s.People) * s.Rate
	return 1 - math.Min(s.Machine, hands)/math.Max(s.Machine, hands)
}

// Slot is a stretch of time the work can be done in.
type Slot struct{ From, To time.Time }

// Hours is the slot's length.
func (s Slot) Hours() float64 { return s.To.Sub(s.From).Hours() }

// Use is the part of a slot a job takes.
type Use struct {
	Slot
	Hours float64
}

// Fill puts hours of work into the slots in order, skipping any shorter than least, and
// gives the parts used and the hours left over when the slots run out.
func Fill(slots []Slot, hours, least float64) ([]Use, float64) {
	var out []Use
	left := hours
	for _, s := range slots {
		if left <= 1e-9 {
			break
		}
		if s.Hours() < least-1e-9 {
			continue
		}
		take := math.Min(left, s.Hours())
		out = append(out, Use{Slot: s, Hours: take})
		left -= take
	}
	return out, math.Max(0, left)
}

// Done is when the work in the uses ends, or zero if there are none.
func Done(us []Use) time.Time {
	if len(us) == 0 {
		return time.Time{}
	}
	last := us[len(us)-1]
	return last.From.Add(time.Duration(last.Hours * float64(time.Hour)))
}
