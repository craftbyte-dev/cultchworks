// Package classify classes a shellfish harvesting area by the E. coli found in the
// shellfish taken from it, as the food authorities do: the share of results under each
// class's limit over a run of years, and no result over its ceiling.
//
//	A: 80% at or under 230 MPN/100 g, none over 700; sold as caught
//	B: 90% at or under 4600, none over 46000; purified or relaid first
//	C: none over 46000; relaid for two months first
//
// Results over 46000 close the area.
package classify

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Result is one E. coli result for an area, MPN in 100 g of flesh and liquor.
type Result struct {
	Day   time.Time
	Area  string
	EColi float64
}

// Class is a harvesting class.
type Class struct {
	Name string
	// Limit is the result Share of the results must be at or under, and Ceiling the one
	// none may pass.
	Limit, Share, Ceiling float64
	// Treatment is what the shellfish need before they are sold.
	Treatment string
}

// Classes run from the cleanest.
var Classes = []Class{
	{"A", 230, 0.8, 700, "none; sold as caught"},
	{"B", 4600, 0.9, 46000, "purified, or relaid in class A water"},
	{"C", 46000, 1, 46000, "relaid for two months in class A or B water"},
}

// Prohibited is the class of an area whose results meet no class.
var Prohibited = Class{Name: "prohibited", Treatment: "no harvest"}

// MaxResults is the most rows a results file may hold.
const MaxResults = 100000

// Read reads a CSV of date, area and E. coli.
func Read(r io.Reader) ([]Result, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the results file is empty")
	}
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"date", "area", "ecoli"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("the results file has no %s column", need)
		}
	}
	var out []Result
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		cell := func(n string) string {
			if i := col[n]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		var x Result
		if x.Day, err = time.Parse("2006-01-02", cell("date")); err != nil {
			return nil, fmt.Errorf("line %d: %q is not a date like 2024-11-06", line, cell("date"))
		}
		if x.Area = cell("area"); x.Area == "" {
			return nil, fmt.Errorf("line %d: no area", line)
		}
		// A laboratory writes a result under its detection limit as <18.
		v := strings.TrimPrefix(cell("ecoli"), "<")
		if x.EColi, err = strconv.ParseFloat(v, 64); err != nil || !(x.EColi >= 0) || x.EColi > 1e7 {
			return nil, fmt.Errorf("line %d: %q is not an E. coli result", line, cell("ecoli"))
		}
		if len(out) == MaxResults {
			return nil, fmt.Errorf("the results file has more than %d rows", MaxResults)
		}
		out = append(out, x)
	}
	if len(out) == 0 {
		return nil, errors.New("the results file has a heading but no results")
	}
	return out, nil
}

// Of classes a set of results: the cleanest class they meet.
func Of(results []float64) Class {
	if len(results) == 0 {
		return Prohibited
	}
	for _, c := range Classes {
		under := 0
		ok := true
		for _, v := range results {
			if v <= c.Limit {
				under++
			}
			if v > c.Ceiling {
				ok = false
			}
		}
		if ok && float64(under) >= c.Share*float64(len(results))-1e-9 {
			return c
		}
	}
	return Prohibited
}

// Area is an area's class over a window.
type Area struct {
	Name    string
	Class   Class
	Results []Result // in the window, oldest first
	// Under is the share of the results at or under each class's limit, A first.
	Under []float64
	Worst Result
}

// Window classes each area on the results in the years before a day, the day included.
func Window(all []Result, on time.Time, years int) []Area {
	from := on.AddDate(-years, 0, 0)
	by := map[string][]Result{}
	for _, r := range all {
		if r.Day.After(from) && !r.Day.After(on) {
			by[r.Area] = append(by[r.Area], r)
		}
	}
	var out []Area
	for name, rs := range by {
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].Day.Before(rs[j].Day) })
		a := Area{Name: name, Results: rs, Worst: rs[0]}
		vs := make([]float64, len(rs))
		for i, r := range rs {
			vs[i] = r.EColi
			if r.EColi > a.Worst.EColi {
				a.Worst = r
			}
		}
		a.Class = Of(vs)
		for _, c := range Classes {
			n := 0
			for _, v := range vs {
				if v <= c.Limit {
					n++
				}
			}
			a.Under = append(a.Under, float64(n)/float64(len(vs)))
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// MaxMonths is the most month ends a history classes on.
const MaxMonths = 240

// Spell is a stretch of month ends an area was classed the same at each.
type Spell struct {
	Area  string
	Class Class
	// Before is the class the area held at the day before the spell began; it has no name
	// if the area held none, or the spell begins the history.
	Before Class
	// From and To are the first and last days of the spell.
	From, To time.Time
	Months   int
}

// MonthEnds are the last day of every month from one day's month that falls before
// another day, then that day.
func MonthEnds(from, to time.Time) []time.Time {
	var out []time.Time
	for m := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC); len(out) < MaxMonths; m = m.AddDate(0, 1, 0) {
		end := m.AddDate(0, 1, -1)
		if !end.Before(to) {
			break
		}
		out = append(out, end)
	}
	return append(out, to)
}

// History classes each area at every month end from one day to another on the years of
// results before it, and gathers the month ends an area kept its class into spells. A
// month end with no result for an area in its window breaks the area's spell. The spells
// come by area, then by day.
func History(all []Result, from, to time.Time, years int) []Spell {
	var out []Spell
	last := map[string]int{}
	ends := MonthEnds(from, to)
	for i, end := range ends {
		for _, a := range Window(all, end, years) {
			j, ok := last[a.Name]
			held := ok && i > 0 && out[j].To.Equal(ends[i-1])
			if held && out[j].Class.Name == a.Class.Name {
				out[j].To = end
				out[j].Months++
				continue
			}
			s := Spell{Area: a.Name, Class: a.Class, From: end, To: end, Months: 1}
			if held {
				s.Before = out[j].Class
			}
			last[a.Name] = len(out)
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Area < out[j].Area })
	return out
}

// Worse says whether one class is dirtier than another: A is the cleanest and a
// prohibited area the dirtiest.
func Worse(c, than Class) bool { return rank(c) > rank(than) }

func rank(c Class) int {
	for i, k := range Classes {
		if k.Name == c.Name {
			return i
		}
	}
	return len(Classes)
}
