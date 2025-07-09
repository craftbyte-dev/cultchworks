package cli

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/sampling"
)

func init() {
	register("monitoring", command{
		about: "check the samples taken against the monitoring plan: every period an area went without a test",
		usage: "cultchworks monitoring [--ecoli RESULTS.csv] [--toxins RESULTS.csv] [--counts COUNTS.csv] [--areas A,B]\n" +
			"       [--from DATE] [--to DATE] [--format F]",
		example: "cultchworks monitoring --ecoli examples/ecoli-results.csv --toxins examples/toxin-results.csv " +
			"--counts examples/phyto-counts.csv",
		run: monitoringCommand,
	})
}

func monitoringCommand(c *call) error {
	fs := c.options()
	ecoliPath := fs.String("ecoli", "", "the E. coli results")
	toxinsPath := fs.String("toxins", "", "the biotoxin results")
	countsPath := fs.String("counts", "", "the harmful algae counts")
	areasText := fs.String("areas", "", "the areas to check, comma separated; every area in the files if not given")
	fromText := fs.String("from", "", "the first day to check; the first sample's, at most three years back, if not given")
	toText := fs.String("to", "", "the day to check up to; the day after the last sample if not given")
	f := formatFlag(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *ecoliPath == "" && *toxinsPath == "" && *countsPath == "" {
		return usagef("give at least one of --ecoli, --toxins and --counts")
	}
	got, err := readSamples(*ecoliPath, *toxinsPath, *countsPath)
	if err != nil {
		return err
	}
	var from, to time.Time
	if *fromText != "" {
		if from, err = date("from", *fromText); err != nil {
			return err
		}
	}
	if *toText != "" {
		if to, err = date("to", *toText); err != nil {
			return err
		}
	}
	if !from.IsZero() && !to.IsZero() && (!to.After(from) || to.Sub(from).Hours()/24 > sampling.MaxDays) {
		return usagef("--to: check from 1 to %d days after --from", sampling.MaxDays)
	}
	// span is the days a test is checked over: its own samples' days, at most three years
	// back from the end, unless the days are given.
	span := func(test string) (time.Time, time.Time) {
		a, b := from, to
		if b.IsZero() {
			b = got.last[test].AddDate(0, 0, 1)
		}
		if a.IsZero() {
			a = got.first[test]
			if back := b.AddDate(-3, 0, 0); a.Before(back) {
				a = back
			}
		}
		return a, b
	}
	areas := got.areas
	if *areasText != "" {
		if areas, err = areaNames(*areasText); err != nil {
			return err
		}
	}
	rows, misses, spans, err := got.check(areas, span)
	if err != nil {
		return err
	}
	findings := sampleFindings(rows, misses)
	if f.json() {
		out := []map[string]any{}
		for _, r := range rows {
			out = append(out, map[string]any{"area": r.area, "test": r.test, "periods": r.periods, "missing": r.missing})
		}
		return emit(c.out, map[string]any{"checked": spans, "areas": out, "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"area", "test", "periods", "sampled", "missing"}}
	for _, r := range rows {
		t.add(r.area, r.test, num(float64(r.periods), 0), pct(float64(r.periods-r.missing)/float64(r.periods), 0),
			num(float64(r.missing), 0))
	}
	t.say("Checked %s.", joinWords(spans))
	t.say("Each whole period of the plan: E. coli monthly, biotoxins and algae weekly from April to October.")
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// areaNames reads a comma separated list of areas, each named once.
func areaNames(text string) ([]string, error) {
	var out []string
	for _, a := range strings.Split(text, ",") {
		a = strings.TrimSpace(a)
		if a == "" || slices.Contains(out, a) {
			return nil, usagef("--areas: %q is empty or given twice", a)
		}
		out = append(out, a)
	}
	return out, nil
}

// samples are the days each test was taken in each area.
type samples struct {
	taken       map[string]sampling.Taken
	first, last map[string]time.Time
	// areas are the areas sampled, in the order the files name them.
	areas []string
}

// readSamples reads the results files given; an empty path is a test not read.
func readSamples(ecoliPath, toxinsPath, countsPath string) (samples, error) {
	s := samples{taken: map[string]sampling.Taken{}, first: map[string]time.Time{}, last: map[string]time.Time{}}
	note := func(test, area string, day time.Time) {
		if s.taken[test] == nil {
			s.taken[test] = sampling.Taken{}
		}
		if _, ok := s.taken[test][area]; !ok && !slices.Contains(s.areas, area) {
			s.areas = append(s.areas, area)
		}
		s.taken[test][area] = append(s.taken[test][area], day)
		if f, ok := s.first[test]; !ok || day.Before(f) {
			s.first[test] = day
		}
		if day.After(s.last[test]) {
			s.last[test] = day
		}
	}
	if ecoliPath != "" {
		rs, err := readResults(ecoliPath)
		if err != nil {
			return s, err
		}
		for _, r := range rs {
			note(sampling.EColi, r.Area, r.Day)
		}
	}
	if toxinsPath != "" {
		rs, err := readToxins(toxinsPath)
		if err != nil {
			return s, err
		}
		for _, r := range rs {
			note(sampling.Biotoxins, r.Area, r.Day)
		}
	}
	if countsPath != "" {
		cs, err := readCounts(countsPath)
		if err != nil {
			return s, err
		}
		for _, x := range cs {
			note(sampling.Phytoplankton, x.Area, x.Day)
		}
	}
	return s, nil
}

// sampleRow is how one test went in one area.
type sampleRow struct {
	area, test       string
	periods, missing int
}

// check finds every whole period of the plan an area went without each test read, over
// the days span gives the test.
func (s samples) check(areas []string, span func(test string) (time.Time, time.Time)) ([]sampleRow, []sampling.Miss, []string, error) {
	var rows []sampleRow
	var misses []sampling.Miss
	var spans []string
	for _, r := range sampling.Rules {
		if s.taken[r.Test] == nil {
			continue
		}
		a, b := span(r.Test)
		if !b.After(a) {
			return nil, nil, nil, usagef("--from and --to leave no days of %s to check", r.Test)
		}
		if b.Sub(a).Hours()/24 > sampling.MaxDays {
			return nil, nil, nil, usagef("--from: check at most %d days of %s", sampling.MaxDays, r.Test)
		}
		periods := len(r.Whole(a, b))
		spans = append(spans, fmt.Sprintf("%s from %s up to %s", r.Test, a.Format(dateLayout), b.Format(dateLayout)))
		if periods == 0 {
			continue
		}
		for _, area := range areas {
			m := sampling.Missing(r, area, a, b, s.taken[r.Test][area])
			misses = append(misses, m...)
			rows = append(rows, sampleRow{area, r.Test, periods, len(m)})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return slices.Index(areas, rows[i].area) < slices.Index(areas, rows[j].area) })
	sort.SliceStable(misses, func(i, j int) bool { return misses[i].Period.From.Before(misses[j].Period.From) })
	return rows, misses, spans, nil
}

// sampleFindings says what was not sampled: an area that went without a test in every
// period in one line, then each period an area went without one.
func sampleFindings(rows []sampleRow, misses []sampling.Miss) []string {
	never := map[string][]string{}
	var areas []string
	for _, r := range rows {
		if r.periods > 0 && r.missing == r.periods {
			if never[r.area] == nil {
				areas = append(areas, r.area)
			}
			never[r.area] = append(never[r.area], r.test)
		}
	}
	// Areas that never had the same tests share a line.
	var out []string
	for i, a := range areas {
		if a == "" {
			continue
		}
		same := []string{a}
		for j := i + 1; j < len(areas); j++ {
			if areas[j] != "" && slices.Equal(never[areas[j]], never[a]) {
				same = append(same, areas[j])
				areas[j] = ""
			}
		}
		out = append(out, fmt.Sprintf("no sample from %s for %s in any period", joinWords(same), joinWords(never[a])))
	}
	rest := slices.DeleteFunc(slices.Clone(misses), func(m sampling.Miss) bool { return slices.Contains(never[m.Area], m.Test) })
	return append(out, missed(rest, "no sample from")...)
}
