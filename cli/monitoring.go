package cli

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/bloom"
	"github.com/craftbyte-dev/cultchworks/classify"
	"github.com/craftbyte-dev/cultchworks/sampling"
	"github.com/craftbyte-dev/cultchworks/toxins"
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

// readWith opens a file and reads it with a reader, naming the file in any error.
func readWith[T any](path string, read func(*os.File) (T, error)) (T, error) {
	fh, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	defer fh.Close()
	v, err := read(fh)
	if err != nil {
		return v, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}

func monitoringCommand(c *call) error {
	fs := c.options()
	ecoliPath := fs.String("ecoli", "", "the E. coli results")
	toxinsPath := fs.String("toxins", "", "the biotoxin results")
	countsPath := fs.String("counts", "", "the harmful algae counts")
	areasText := fs.String("areas", "", "the areas to check, comma separated; every area in the files if not given")
	fromText := fs.String("from", "", "the first day to check; the first sample's, at most three years back, if not given")
	toText := fs.String("to", "", "the day to check up to; the day after the last sample if not given")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *ecoliPath == "" && *toxinsPath == "" && *countsPath == "" {
		return usagef("give at least one of --ecoli, --toxins and --counts")
	}
	taken := map[string]sampling.Taken{}
	first, last := map[string]time.Time{}, map[string]time.Time{}
	var seen []string
	note := func(test, area string, day time.Time) {
		if taken[test] == nil {
			taken[test] = sampling.Taken{}
		}
		if _, ok := taken[test][area]; !ok && !slices.Contains(seen, area) {
			seen = append(seen, area)
		}
		taken[test][area] = append(taken[test][area], day)
		if f, ok := first[test]; !ok || day.Before(f) {
			first[test] = day
		}
		if day.After(last[test]) {
			last[test] = day
		}
	}
	if *ecoliPath != "" {
		rs, err := readWith(*ecoliPath, func(fh *os.File) ([]classify.Result, error) { return classify.Read(fh) })
		if err != nil {
			return err
		}
		for _, r := range rs {
			note(sampling.EColi, r.Area, r.Day)
		}
	}
	if *toxinsPath != "" {
		rs, err := readWith(*toxinsPath, func(fh *os.File) ([]toxins.Result, error) { return toxins.Read(fh) })
		if err != nil {
			return err
		}
		for _, r := range rs {
			note(sampling.Biotoxins, r.Area, r.Day)
		}
	}
	if *countsPath != "" {
		cs, err := readWith(*countsPath, func(fh *os.File) ([]bloom.Count, error) { return bloom.Read(fh) })
		if err != nil {
			return err
		}
		for _, x := range cs {
			note(sampling.Phytoplankton, x.Area, x.Day)
		}
	}
	var from, to time.Time
	var err error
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
			b = last[test].AddDate(0, 0, 1)
		}
		if a.IsZero() {
			a = first[test]
			if back := b.AddDate(-3, 0, 0); a.Before(back) {
				a = back
			}
		}
		return a, b
	}
	areas := seen
	if *areasText != "" {
		if areas, err = areaNames(*areasText); err != nil {
			return err
		}
	}
	var misses []sampling.Miss
	type row struct {
		area, test       string
		periods, missing int
	}
	var rows []row
	var spans []string
	for _, r := range sampling.Rules {
		if taken[r.Test] == nil {
			continue
		}
		a, b := span(r.Test)
		if !b.After(a) {
			return usagef("--from and --to leave no days of %s to check", r.Test)
		}
		if b.Sub(a).Hours()/24 > sampling.MaxDays {
			return usagef("--from: check at most %d days of %s", sampling.MaxDays, r.Test)
		}
		periods := len(r.Whole(a, b))
		spans = append(spans, fmt.Sprintf("%s from %s up to %s", r.Test, a.Format(dateLayout), b.Format(dateLayout)))
		if periods == 0 {
			continue
		}
		for _, area := range areas {
			m := sampling.Missing(r, area, a, b, taken[r.Test][area])
			misses = append(misses, m...)
			rows = append(rows, row{area, r.Test, periods, len(m)})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return slices.Index(areas, rows[i].area) < slices.Index(areas, rows[j].area) })
	sort.SliceStable(misses, func(i, j int) bool { return misses[i].Period.From.Before(misses[j].Period.From) })
	findings := missed(misses, "no sample from")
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
