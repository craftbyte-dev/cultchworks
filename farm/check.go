package farm

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Problem is something wrong in a record, with where it was found.
type Problem struct {
	Where, What string
}

func (p Problem) String() string { return p.Where + ": " + p.What }

// Classes are the classes an area may be given.
var Classes = []string{"A", "B", "C", "prohibited"}

// Check lists every problem in a record, in the order of the file. A record with none
// can be read by every command that takes one.
func Check(f Farm) []Problem {
	var out []Problem
	add := func(where, format string, a ...any) {
		out = append(out, Problem{where, fmt.Sprintf(format, a...)})
	}
	if f.Name == "" {
		add("farm", "the farm has no name")
	}
	areas := map[string]bool{}
	for i, a := range f.Areas {
		where := fmt.Sprintf("area %d", i+1)
		if a.Name != "" {
			where = fmt.Sprintf("area %q", a.Name)
		}
		switch {
		case a.Name == "":
			add(where, "the area has no name")
		case areas[a.Name]:
			add(where, "a second area has this name")
		}
		areas[a.Name] = true
		if !slices.Contains(Classes, a.Class) {
			add(where, "class %q is not A, B, C or prohibited", a.Class)
		}
		if a.Trestles < 0 || a.PerTrestle < 0 || (a.Trestles > 0) != (a.PerTrestle > 0) {
			add(where, "give trestles and bags_per_trestle together, both above zero, or neither")
		}
	}
	ids := map[string]bool{}
	for i, l := range f.Lots {
		where := fmt.Sprintf("lot %d", i+1)
		if l.ID != "" {
			where = "lot " + l.ID
		}
		switch {
		case l.ID == "":
			add(where, "the lot has no id")
		case ids[l.ID]:
			add(where, "a second lot has this id")
		}
		ids[l.ID] = true
		sp, err := species.Find(l.Species)
		known := err == nil
		if !known {
			add(where, "species %q is not one the farm grows", l.Species)
		}
		if !areas[l.Area] {
			add(where, "area %q is not in the record", l.Area)
		}
		placed := l.PlacedOn()
		if placed.IsZero() {
			add(where, "placed %q is not a day like 2024-04-10", l.Placed)
		}
		if l.Count < 1 {
			add(where, "the lot must hold at least one animal")
		}
		if known && !(l.Size > 0 && l.Size < sp.LInf) {
			add(where, "a %s is above 0 and under %v mm, not %v", sp.Name, sp.LInf, l.Size)
		}
		out = append(out, checkEvents(where, l, sp, known, areas)...)
	}
	return out
}

func checkEvents(where string, l Lot, sp species.Species, known bool, areas map[string]bool) []Problem {
	var out []Problem
	add := func(i int, format string, a ...any) {
		out = append(out, Problem{fmt.Sprintf("%s event %d", where, i+1), fmt.Sprintf(format, a...)})
	}
	alive, size, area := l.Count, l.Size, l.Area
	last := l.PlacedOn()
	for i, e := range l.Events {
		d := e.Day()
		switch {
		case d.IsZero():
			add(i, "on %q is not a day like 2024-07-02", e.On)
		case !last.IsZero() && d.Before(last):
			add(i, "%s comes before %s", e.On, last.Format(DateLayout))
		}
		if !d.IsZero() {
			last = d
		}
		switch e.Kind {
		case Grade:
			if e.Count < 0 || e.Count > alive {
				add(i, "a grade keeps 0 to the %d alive, not %d", alive, e.Count)
			}
			if known && !(e.Size > 0 && e.Size < sp.LInf) {
				add(i, "a %s is above 0 and under %v mm, not %v", sp.Name, sp.LInf, e.Size)
			}
			alive, size = e.Count, e.Size
		case Move:
			switch {
			case !areas[e.Area]:
				add(i, "area %q is not in the record", e.Area)
			case e.Area == area:
				add(i, "the lot is already in %s", e.Area)
			}
			area = e.Area
		case Loss, Harvest:
			if e.Count < 1 || e.Count > alive {
				add(i, "a %s takes 1 to the %d alive, not %d", e.Kind, alive, e.Count)
			}
			alive -= e.Count
			if e.Kind == Harvest {
				out = append(out, checkWeight(fmt.Sprintf("%s event %d", where, i+1), e, sp, known, size)...)
			}
		default:
			add(i, "kind %q is not grade, move, loss or harvest", e.Kind)
		}
	}
	return out
}

// checkWeight holds a harvest's weight against the weight its count would have at the
// size the lot last graded at: more than half as much again either way is a slip.
func checkWeight(where string, e Event, sp species.Species, known bool, size float64) []Problem {
	if !(e.Kg > 0) {
		return []Problem{{where, "a harvest gives its weight in kg"}}
	}
	if !known || e.Count < 1 || !(size > 0) {
		return nil
	}
	each := e.Kg * 1000 / float64(e.Count)
	want := sp.Weight(size)
	if r := each / want; r > 1.5 || r < 1/1.5 {
		return []Problem{{where, fmt.Sprintf("%.0f g each is far from the %.0f g a %s of %v mm weighs",
			each, want, sp.Name, size)}}
	}
	return nil
}

// Advice is what a strict check adds on a day: things not wrong in the record but worth
// a look on the farm.
func Advice(f Farm, on time.Time) []Problem {
	var out []Problem
	for _, l := range f.Lots {
		if l.PlacedOn().After(on) {
			continue
		}
		s := l.On(on)
		where := "lot " + l.ID
		last := l.PlacedOn()
		for _, e := range l.Events {
			if d := e.Day(); !d.After(on) && d.After(last) {
				last = d
			}
		}
		if s.Alive > 0 && on.Sub(last) > 365*24*time.Hour {
			out = append(out, Problem{where, fmt.Sprintf("nothing recorded since %s, over a year", last.Format(DateLayout))})
		}
		for _, e := range l.Events {
			if e.Kind != Harvest || e.Day().After(on) {
				continue
			}
			a, ok := f.Area(l.On(e.Day()).Area)
			if ok && (a.Class == "C" || a.Class == "prohibited") {
				out = append(out, Problem{where, fmt.Sprintf("harvested on %s from %s, class %s", e.On, a.Name, a.Class)})
			}
		}
		if sp, err := species.Find(l.Species); err == nil && s.Alive > 0 && s.Size >= sp.Market &&
			on.Sub(s.Sized) > 120*24*time.Hour {
			out = append(out, Problem{where, fmt.Sprintf("%d at market size, not graded for %.0f days", s.Alive,
				math.Floor(on.Sub(s.Sized).Hours()/24))})
		}
	}
	return out
}
