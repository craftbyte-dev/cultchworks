// Package relaying times the relaying of shellfish from a dirty harvesting area to a
// clean one, where they clear themselves by feeding in the cleaner water. A class B lot
// goes to class A water, a class C lot to class A or B, and either stays two months. A day
// the water is too cold for the animals to feed does not count to the two months.
package relaying

import (
	"errors"
	"fmt"
	"time"
)

// Months is how long a relaid lot must stay.
const Months = 2

// MaxDays is the longest a relaying is followed before it is given up as too cold.
const MaxDays = 366

// Allowed says whether a lot may be relaid from an area of one class to one of another.
func Allowed(from, to string) error {
	switch from {
	case "A":
		return errors.New("a class A lot needs no relaying")
	case "B":
		if to != "A" {
			return fmt.Errorf("a class B lot is relaid in class A water, not class %s", to)
		}
	case "C":
		if to != "A" && to != "B" {
			return fmt.Errorf("a class C lot is relaid in class A or B water, not class %s", to)
		}
	default:
		return fmt.Errorf("a lot from a %s area may not be relaid", from)
	}
	return nil
}

// Plan is when a relaid lot may come out.
type Plan struct {
	In, Out time.Time
	// Days is the days it must feed, and Cold the days too cold to count.
	Days, Cold int
}

// ErrTooCold is given when the water stays too cold to finish within MaxDays.
var ErrTooCold = errors.New("the water is too cold to finish the relaying")

// For plans a lot relaid on a day. feeds says whether the water lets the animals feed on
// a day; the lot comes out the day after the last day it must feed.
func For(in time.Time, feeds func(day time.Time) bool) (Plan, error) {
	in = time.Date(in.Year(), in.Month(), in.Day(), 0, 0, 0, 0, time.UTC)
	p := Plan{In: in, Days: int(in.AddDate(0, Months, 0).Sub(in).Hours() / 24)}
	counted := 0
	for d := in; ; d = d.AddDate(0, 0, 1) {
		if d.Sub(in).Hours()/24 >= MaxDays {
			return p, ErrTooCold
		}
		if feeds(d) {
			counted++
		} else {
			p.Cold++
		}
		if counted == p.Days {
			p.Out = d.AddDate(0, 0, 1)
			return p, nil
		}
	}
}
