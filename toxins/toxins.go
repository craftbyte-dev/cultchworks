// Package toxins follows the biotoxin results from a farm's harvesting areas. Algae the
// shellfish filter make toxins that cooking does not destroy, so an area closes when a
// result passes a toxin's limit and opens again only on two clear results for that toxin
// taken far enough apart.
package toxins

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

// Toxin is a toxin group with its regulatory limit.
type Toxin struct {
	Name, About string
	Limit       float64
	Unit        string
}

// Toxins are the groups tested for.
var Toxins = []Toxin{
	{"ASP", "amnesic, domoic acid", 20, "mg/kg"},
	{"PSP", "paralytic, saxitoxins", 800, "µg STX eq/kg"},
	{"DSP", "diarrhetic, okadaic acid group", 160, "µg OA eq/kg"},
}

// Find finds a toxin group by name, in any case.
func Find(name string) (Toxin, bool) {
	for _, t := range Toxins {
		if strings.EqualFold(t.Name, strings.TrimSpace(name)) {
			return t, true
		}
	}
	return Toxin{}, false
}

// Result is one test of an area's shellfish for a toxin.
type Result struct {
	Day   time.Time
	Area  string
	Toxin Toxin
	Value float64
	// Detected is false for a result under the laboratory's limit of detection.
	Detected bool
}

// Over says whether the result passes its toxin's limit.
func (r Result) Over() bool { return r.Value > r.Toxin.Limit }

// MaxResults is the most rows a results file may hold.
const MaxResults = 100000

// Read reads a CSV of date, area, toxin and result. A result written <LOD or nd was under
// the limit of detection.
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
	for _, need := range []string{"date", "area", "toxin", "result"} {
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
		field := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		day, err := time.Parse("2006-01-02", field("date"))
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a date like 2024-07-22", line, field("date"))
		}
		area := field("area")
		if area == "" {
			return nil, fmt.Errorf("line %d: the area is blank", line)
		}
		toxin, ok := Find(field("toxin"))
		if !ok {
			return nil, fmt.Errorf("line %d: %q is not ASP, PSP or DSP", line, field("toxin"))
		}
		res := Result{Day: day, Area: area, Toxin: toxin}
		switch text := field("result"); strings.ToLower(text) {
		case "<lod", "nd":
		default:
			v, err := strconv.ParseFloat(text, 64)
			if err != nil || !(v >= 0) || v > toxin.Limit*1000 {
				return nil, fmt.Errorf("line %d: %q is not a result in %s", line, text, toxin.Unit)
			}
			res.Value, res.Detected = v, true
		}
		if len(out) == MaxResults {
			return nil, fmt.Errorf("the results file has more than %d rows", MaxResults)
		}
		out = append(out, res)
	}
	if len(out) == 0 {
		return nil, errors.New("the results file has a heading but no results")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out, nil
}

// Closure is a stretch an area was shut for one toxin.
type Closure struct {
	Area  string
	Toxin Toxin
	From  time.Time
	// To is the day the second clear result came back, and zero while the area is shut.
	To   time.Time
	Peak Result
}

// Open says whether the closure has ended.
func (c Closure) Open() bool { return !c.To.IsZero() }

// Closures follows each area and toxin through the results. A result over the limit shuts
// the area for that toxin; it opens on the second of two clear results in a row, taken at
// least apart from each other.
func Closures(results []Result, apart time.Duration) []Closure {
	type key struct{ area, toxin string }
	type state struct {
		at    int // the closure in out, or -1
		clear time.Time
	}
	states := map[key]*state{}
	var out []Closure
	for _, r := range results {
		k := key{r.Area, r.Toxin.Name}
		s := states[k]
		if s == nil {
			s = &state{at: -1}
			states[k] = s
		}
		switch {
		case r.Over() && s.at < 0:
			out = append(out, Closure{Area: r.Area, Toxin: r.Toxin, From: r.Day, Peak: r})
			s.at = len(out) - 1
		case r.Over():
			s.clear = time.Time{}
			if c := &out[s.at]; r.Value > c.Peak.Value {
				c.Peak = r
			}
		case s.at < 0:
		case s.clear.IsZero():
			s.clear = r.Day
		case r.Day.Sub(s.clear) >= apart:
			out[s.at].To = r.Day
			s.at, s.clear = -1, time.Time{}
		}
	}
	return out
}

// Shut lists the closures in force on a day.
func Shut(cs []Closure, day time.Time) []Closure {
	var out []Closure
	for _, c := range cs {
		if !day.Before(c.From) && (!c.Open() || day.Before(c.To)) {
			out = append(out, c)
		}
	}
	return out
}

// Areas lists the areas in the results, in the order first seen.
func Areas(results []Result) []string {
	var out []string
	seen := map[string]bool{}
	for _, r := range results {
		if !seen[r.Area] {
			seen[r.Area] = true
			out = append(out, r.Area)
		}
	}
	return out
}

// Latest is an area's last result on or before a day for each toxin, in the order of
// Toxins; a toxin it has no result for is left as the zero Result.
func Latest(results []Result, area string, day time.Time) []Result {
	out := make([]Result, len(Toxins))
	for _, r := range results {
		if r.Area != area || r.Day.After(day) {
			continue
		}
		for i, t := range Toxins {
			if t.Name == r.Toxin.Name {
				out[i] = r
			}
		}
	}
	return out
}
