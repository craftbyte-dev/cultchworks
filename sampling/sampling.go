// Package sampling plans the samples a harvesting area's monitoring asks for: flesh for
// E. coli every month, flesh for biotoxins and water for harmful algae every week through
// the bloom season and less often outside it. Each sample goes on a day that is fit to go
// out, and on a day the area is visited already where there is one, so one trip takes
// several samples.
package sampling

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// Every is how often a test is taken.
type Every int

const (
	Weekly Every = iota + 1
	Fortnightly
	Monthly
)

func (e Every) String() string {
	switch e {
	case Weekly:
		return "weekly"
	case Fortnightly:
		return "fortnightly"
	case Monthly:
		return "monthly"
	}
	return fmt.Sprintf("every(%d)", int(e))
}

// length is a period's usual length; a month is never cut, so it is given as none.
func (e Every) length() time.Duration {
	switch e {
	case Weekly:
		return 7 * 24 * time.Hour
	case Fortnightly:
		return 14 * 24 * time.Hour
	}
	return 0
}

// Rule is how often a test is taken: In from the month From to the month To, Out the
// rest of the year.
type Rule struct {
	Test     string
	From, To time.Month
	In, Out  Every
}

// At is how often the test is taken in a month.
func (r Rule) At(m time.Month) Every {
	in := m >= r.From && m <= r.To
	if r.From > r.To {
		// a season over the new year
		in = m >= r.From || m <= r.To
	}
	if in {
		return r.In
	}
	return r.Out
}

// Tests names the tests in a monitoring plan.
const (
	EColi         = "E. coli"
	Biotoxins     = "biotoxins"
	Phytoplankton = "phytoplankton"
)

// Rules are the plan the commands use: the bloom season runs April to October.
var Rules = []Rule{
	{Test: EColi, From: time.January, To: time.December, In: Monthly, Out: Monthly},
	{Test: Biotoxins, From: time.April, To: time.October, In: Weekly, Out: Monthly},
	{Test: Phytoplankton, From: time.April, To: time.October, In: Weekly, Out: Fortnightly},
}

// Period is a stretch one sample of a test must fall in, From up to To.
type Period struct {
	From, To time.Time
	Every    Every
}

// Contains says whether a day falls in the period.
func (p Period) Contains(day time.Time) bool { return !day.Before(p.From) && day.Before(p.To) }

// MaxDays is the longest plan made.
const MaxDays = 3 * 366

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Periods splits the days from one day up to another into a rule's periods: weeks from
// Monday, fortnights from the Monday of the first week, and calendar months. A period
// ends with its month where the month after is taken at another frequency, a stub shorter
// than half a period joins its neighbour, and the first and last are cut to the days
// given.
func (r Rule) Periods(from, to time.Time) []Period {
	from, to = midnight(from), midnight(to)
	var out []Period
	monday := from.AddDate(0, 0, -((int(from.Weekday()) + 6) % 7))
	for at := from; at.Before(to); {
		every := r.At(at.Month())
		var end time.Time
		switch every {
		case Weekly:
			end = monday.AddDate(0, 0, 7*(int(at.Sub(monday).Hours()/24)/7+1))
		case Fortnightly:
			end = monday.AddDate(0, 0, 14*(int(at.Sub(monday).Hours()/24)/14+1))
		default:
			end = time.Date(at.Year(), at.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		}
		// A stub shorter than half a period, where a plan or a season starts mid-week,
		// runs on to the end of the period after it.
		if end.Sub(at) < every.length()/2 {
			end = end.Add(every.length())
		}
		// Where the month after is taken at another frequency, the period stops at the
		// month's end, and a stub left before it shorter than half a period joins it.
		next := time.Date(at.Year(), at.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		if r.At(next.Month()) != every && (next.Before(end) || next.Sub(end) < every.length()/2) {
			end = next
		}
		if end.After(to) {
			end = to
		}
		out = append(out, Period{From: at, To: end, Every: every})
		at = end
	}
	return out
}

// Visit is one trip to an area and the samples taken on it.
type Visit struct {
	Day   time.Time
	Area  string
	Tests []string
}

// Miss is a period with no day fit to take a test's sample in.
type Miss struct {
	Area, Test string
	Period     Period
}

// Plan places every sample the rules ask for in each area from one day up to another.
// good says whether a day is fit to go out to an area. The most frequent tests are placed
// first, each on the first good day of its period; a less frequent one goes on a day its
// area is visited in its period already where there is one, else on the first good day.
func Plan(areas []string, from, to time.Time, rules []Rule, good func(day time.Time, area string) bool) ([]Visit, []Miss, error) {
	from, to = midnight(from), midnight(to)
	if !to.After(from) {
		return nil, nil, errors.New("the plan ends before it starts")
	}
	if to.Sub(from).Hours()/24 > MaxDays {
		return nil, nil, fmt.Errorf("a plan of more than %d days", MaxDays)
	}
	if len(areas) == 0 || len(rules) == 0 {
		return nil, nil, errors.New("the plan has no areas or no tests")
	}
	order := append([]Rule(nil), rules...)
	sort.SliceStable(order, func(i, j int) bool { return frequency(order[i], from) < frequency(order[j], from) })
	type key struct {
		day  time.Time
		area string
	}
	taken := map[key][]string{}
	var misses []Miss
	for _, area := range areas {
		for _, r := range order {
			for _, p := range r.Periods(from, to) {
				day, ok := time.Time{}, false
				for d := p.From; d.Before(p.To); d = d.AddDate(0, 0, 1) {
					if _, visited := taken[key{d, area}]; visited {
						day, ok = d, true
						break
					}
				}
				for d := p.From; !ok && d.Before(p.To); d = d.AddDate(0, 0, 1) {
					if good(d, area) {
						day, ok = d, true
					}
				}
				if !ok {
					misses = append(misses, Miss{Area: area, Test: r.Test, Period: p})
					continue
				}
				taken[key{day, area}] = append(taken[key{day, area}], r.Test)
			}
		}
	}
	rank := map[string]int{}
	for i, r := range rules {
		rank[r.Test] = i
	}
	where := map[string]int{}
	for i, a := range areas {
		where[a] = i
	}
	visits := make([]Visit, 0, len(taken))
	for k, tests := range taken {
		sort.Slice(tests, func(i, j int) bool { return rank[tests[i]] < rank[tests[j]] })
		visits = append(visits, Visit{Day: k.day, Area: k.area, Tests: tests})
	}
	sort.Slice(visits, func(i, j int) bool {
		if !visits[i].Day.Equal(visits[j].Day) {
			return visits[i].Day.Before(visits[j].Day)
		}
		return where[visits[i].Area] < where[visits[j].Area]
	})
	sort.SliceStable(misses, func(i, j int) bool {
		a, b := misses[i], misses[j]
		switch {
		case !a.Period.From.Equal(b.Period.From):
			return a.Period.From.Before(b.Period.From)
		case a.Area != b.Area:
			return where[a.Area] < where[b.Area]
		}
		return rank[a.Test] < rank[b.Test]
	})
	return visits, misses, nil
}

// frequency ranks a rule by how often it is taken through a plan's first month.
func frequency(r Rule, from time.Time) Every { return r.At(from.Month()) }

// Samples counts the samples in a plan.
func Samples(visits []Visit) int {
	n := 0
	for _, v := range visits {
		n += len(v.Tests)
	}
	return n
}

// Taken is the days a test's samples were taken, by area.
type Taken map[string][]time.Time

// Whole lists a rule's periods that fall wholly from one day up to another, on the grid a
// plan from that day would use; a period cut by either end is left out, since its sample
// may lie past the end.
func (r Rule) Whole(from, to time.Time) []Period {
	from, to = midnight(from), midnight(to)
	// eight weeks either side keeps the weeks and fortnights where they were
	var out []Period
	for _, p := range r.Periods(from.AddDate(0, 0, -56), to.AddDate(0, 0, 56)) {
		if !p.From.Before(from) && !p.To.After(to) {
			out = append(out, p)
		}
	}
	return out
}

// Missing lists the whole periods of a rule in which an area had no sample, from one day
// up to another.
func Missing(r Rule, area string, from, to time.Time, days []time.Time) []Miss {
	var out []Miss
	for _, p := range r.Whole(from, to) {
		found := false
		for _, d := range days {
			if p.Contains(midnight(d)) {
				found = true
				break
			}
		}
		if !found {
			out = append(out, Miss{Area: area, Test: r.Test, Period: p})
		}
	}
	return out
}
