package farm

import (
	"sort"
	"time"
)

// Taken is one harvest from the record with the lot and area it came from.
type Taken struct {
	Lot   Lot
	Event Event
	// Area is where the lot stood on the day, and Size its length at the last grade.
	Area string
	Size float64
}

// Day is the day of the harvest.
func (t Taken) Day() time.Time { return t.Event.Day() }

// Harvests lists every harvest in the record from one day to another, both counted, in
// day order; a zero day leaves that end open.
func (f Farm) Harvests(from, to time.Time) []Taken {
	var out []Taken
	for _, l := range f.Lots {
		for _, e := range l.Events {
			d := e.Day()
			if e.Kind != Harvest || (!from.IsZero() && d.Before(from)) || (!to.IsZero() && d.After(to)) {
				continue
			}
			s := l.On(d)
			out = append(out, Taken{Lot: l, Event: e, Area: s.Area, Size: s.Size})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Day().Before(out[j].Day()) })
	return out
}
