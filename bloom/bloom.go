// Package bloom reads the harmful algae counted in a farm's water samples. Each genus has
// a trigger: a count at or over it warns that the toxin it makes may soon be in the
// shellfish, so the flesh is tested sooner, often well before a toxin result shuts the area.
package bloom

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/toxins"
)

// Genus is a harmful algae genus, the toxin group it makes and its trigger in cells a litre.
type Genus struct {
	Name    string
	Toxin   string
	Trigger float64
}

// Genera are the genera counted.
var Genera = []Genus{
	{"Alexandrium", "PSP", 40},
	{"Pseudo-nitzschia", "ASP", 150000},
	{"Dinophysis", "DSP", 100},
}

// Find finds a genus by name, in any case.
func Find(name string) (Genus, bool) {
	for _, g := range Genera {
		if strings.EqualFold(g.Name, strings.TrimSpace(name)) {
			return g, true
		}
	}
	return Genus{}, false
}

// Count is one water sample's count of a genus.
type Count struct {
	Day   time.Time
	Area  string
	Genus Genus
	Cells float64
}

// Over says whether the count is at or over its genus's trigger.
func (c Count) Over() bool { return c.Cells >= c.Genus.Trigger }

// MaxCounts is the most rows a counts file may hold.
const MaxCounts = 100000

// Read reads a CSV of date, area, genus and cells a litre, and puts it in date order.
func Read(r io.Reader) ([]Count, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the counts file is empty")
	}
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"date", "area", "genus", "cells"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("the counts file has no %s column", need)
		}
	}
	var out []Count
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
			return nil, fmt.Errorf("line %d: %q is not a date like 2024-07-08", line, field("date"))
		}
		if field("area") == "" {
			return nil, fmt.Errorf("line %d: the area is blank", line)
		}
		g, ok := Find(field("genus"))
		if !ok {
			return nil, fmt.Errorf("line %d: %q is not a genus counted here", line, field("genus"))
		}
		cells, err := strconv.ParseFloat(field("cells"), 64)
		if err != nil || !(cells >= 0) || cells > 1e9 {
			return nil, fmt.Errorf("line %d: %q is not a count of cells a litre", line, field("cells"))
		}
		if len(out) == MaxCounts {
			return nil, fmt.Errorf("the counts file has more than %d rows", MaxCounts)
		}
		out = append(out, Count{Day: day, Area: field("area"), Genus: g, Cells: cells})
	}
	if len(out) == 0 {
		return nil, errors.New("the counts file has a heading but no counts")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out, nil
}

// Episode is a run of counts of one genus at one area, each at or over its trigger.
type Episode struct {
	Area  string
	Genus Genus
	// From is the first count over the trigger and To the last; Running says the latest
	// count was still over it.
	From, To time.Time
	Samples  int
	Peak     Count
	Running  bool
}

// Episodes gathers the counts over their triggers into runs. A run ends at the first count
// of that genus at that area under the trigger.
func Episodes(counts []Count) []Episode {
	type key struct{ area, genus string }
	at := map[key]int{}
	var out []Episode
	for _, c := range counts {
		k := key{c.Area, c.Genus.Name}
		i, open := at[k]
		switch {
		case c.Over() && open:
			e := &out[i]
			e.To = c.Day
			e.Samples++
			if c.Cells > e.Peak.Cells {
				e.Peak = c
			}
		case c.Over():
			out = append(out, Episode{Area: c.Area, Genus: c.Genus, From: c.Day, To: c.Day, Samples: 1, Peak: c,
				Running: true})
			at[k] = len(out) - 1
		case open:
			out[i].Running = false
			delete(at, k)
		}
	}
	return out
}

// Closed finds the first closure for the episode's area and toxin that began from the
// day the episode did up to warn after it, and false if the toxin never shut the area.
func (e Episode) Closed(cs []toxins.Closure, warn time.Duration) (toxins.Closure, bool) {
	for _, c := range cs {
		if c.Area == e.Area && c.Toxin.Name == e.Genus.Toxin && !c.From.Before(e.From) &&
			c.From.Sub(e.From) <= warn {
			return c, true
		}
	}
	return toxins.Closure{}, false
}

// Tested finds the first flesh result for the episode's area and toxin taken from the day
// the episode began up to within after it.
func (e Episode) Tested(results []toxins.Result, within time.Duration) (toxins.Result, bool) {
	for _, r := range results {
		if r.Area == e.Area && r.Toxin.Name == e.Genus.Toxin && !r.Day.Before(e.From) &&
			r.Day.Sub(e.From) <= within {
			return r, true
		}
	}
	return toxins.Result{}, false
}
