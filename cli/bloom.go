package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/cultchworks/bloom"
	"github.com/craftbyte-dev/cultchworks/toxins"
)

func init() {
	register("bloom", command{
		about: "find where harmful algae passed their triggers, and whether the flesh was tested and the toxin followed",
		usage: "cultchworks bloom COUNTS.csv [--toxins RESULTS.csv] [--on DATE] [--test-within TIME] [--warn TIME]\n" +
			"       [--apart TIME] [--format F]",
		example: "cultchworks bloom examples/phyto-counts.csv --toxins examples/toxin-results.csv",
		run:     bloomCommand,
	})
}

func readCounts(path string) ([]bloom.Count, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	cs, err := bloom.Read(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cs, nil
}

func bloomCommand(c *call) error {
	fs := c.options()
	toxinsPath := fs.String("toxins", "", "the flesh results, to see whether each trigger was tested and shut the area")
	onText := fs.String("on", "", "the day to report to; the last count's day if not given")
	withinText := fs.String("test-within", "7d", "how soon after a trigger the flesh must be tested")
	warnText := fs.String("warn", "28d", "how long after a trigger a closure still counts as following it")
	apartText := fs.String("apart", "7d", "how far apart the two clear results that open an area must be")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one counts file")
	}
	within, err := hoursOption("test-within", *withinText)
	if err != nil {
		return err
	}
	warn, err := hoursOption("warn", *warnText)
	if err != nil {
		return err
	}
	apart, err := hoursOption("apart", *apartText)
	if err != nil {
		return err
	}
	all, err := readCounts(words[0])
	if err != nil {
		return err
	}
	on := all[len(all)-1].Day
	if *onText != "" {
		if on, err = date("on", *onText); err != nil {
			return err
		}
	}
	var counts []bloom.Count
	for _, x := range all {
		if !x.Day.After(on) {
			counts = append(counts, x)
		}
	}
	if len(counts) == 0 {
		return fmt.Errorf("%s has no count on or before %s", words[0], on.Format(dateLayout))
	}
	var results []toxins.Result
	var closures []toxins.Closure
	if *toxinsPath != "" {
		every, err := readToxins(*toxinsPath)
		if err != nil {
			return err
		}
		for _, r := range every {
			if !r.Day.After(on) {
				results = append(results, r)
			}
		}
		closures = toxins.Closures(results, apart)
	}
	eps := bloom.Episodes(counts)
	var findings []string
	type row struct {
		e      bloom.Episode
		tested string
		shut   string
		lead   float64
	}
	var rows []row
	for _, e := range eps {
		r := row{e: e, lead: -1}
		if *toxinsPath != "" {
			if t, ok := e.Tested(results, within); ok {
				r.tested = t.Day.Format(dateLayout)
			} else if on.Sub(e.From) > within {
				findings = append(findings, fmt.Sprintf("%s passed its trigger at %s on %s and no %s test followed "+
					"within %s", e.Genus.Name, e.Area, e.From.Format(dateLayout), e.Genus.Toxin,
					count(int(within.Hours()/24), "day")))
			}
			if cl, ok := e.Closed(closures, warn); ok {
				r.shut = cl.From.Format(dateLayout)
				r.lead = cl.From.Sub(e.From).Hours() / 24
			}
		}
		if e.Running {
			findings = append(findings, fmt.Sprintf("%s is over its trigger at %s, %s cells a litre on %s: test "+
				"the flesh for %s", e.Genus.Name, e.Area, num(e.Peak.Cells, 0), e.To.Format(dateLayout), e.Genus.Toxin))
		}
		rows = append(rows, r)
	}
	if f.json() {
		var out []map[string]any
		for _, r := range rows {
			doc := map[string]any{"area": r.e.Area, "genus": r.e.Genus.Name, "toxin": r.e.Genus.Toxin,
				"from": r.e.From.Format(dateLayout), "to": r.e.To.Format(dateLayout), "samples": r.e.Samples,
				"most_cells": r.e.Peak.Cells, "running": r.e.Running}
			if *toxinsPath != "" {
				doc["tested"], doc["shut"] = r.tested, r.shut
				if r.lead >= 0 {
					doc["lead_days"] = r.lead
				}
			}
			out = append(out, doc)
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "episodes": out,
			"findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"area", "genus", "over from", "to", "samples", "most cells/L"}}
	if *toxinsPath != "" {
		t.columns = append(t.columns, "tested", "toxin shut")
	}
	led := 0
	for _, r := range rows {
		to := r.e.To.Format(dateLayout)
		if r.e.Running {
			to = "still over"
		}
		cells := []string{r.e.Area, r.e.Genus.Name, r.e.From.Format(dateLayout), to, num(float64(r.e.Samples), 0),
			num(r.e.Peak.Cells, 0)}
		if *toxinsPath != "" {
			tested, shut := r.tested, "no"
			if tested == "" {
				tested = "no"
			}
			if r.lead >= 0 {
				shut = fmt.Sprintf("%s, %s later", r.shut, count(int(r.lead), "day"))
				led++
			}
			cells = append(cells, tested, shut)
		}
		t.add(cells...)
	}
	if len(rows) == 0 {
		t.say("No count passed its trigger to %s.", on.Format(dateLayout))
	} else {
		t.say("%s of a genus over its trigger to %s.", count(len(rows), "run"), on.Format(dateLayout))
	}
	if *toxinsPath != "" {
		t.say("%d of them went on to shut the area for their toxin within %s.", led,
			count(int(warn.Hours()/24), "day"))
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
