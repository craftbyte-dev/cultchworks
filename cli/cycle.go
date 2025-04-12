package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/cultchworks/depuration"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("cycle", command{
		about:   "follow a depuration tank's log to see when the batch was done, restarting the clock on each breach",
		usage:   "cultchworks cycle TANK-LOG.csv --species S [--hours N] [--gap TIME] [--format F] [--units U]",
		example: "cultchworks cycle examples/tank-log.csv --species pacific",
		run:     cycleCommand,
	})
}

func readTankLog(path string) ([]depuration.Reading, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	log, err := depuration.ReadLog(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return log, nil
}

func cycleCommand(c *call) error {
	fs := c.options()
	speciesName := fs.String("species", "", "the species in the batch")
	hours := fs.Float64("hours", depuration.Hours, "the cycle to run, hours")
	gapText := fs.String("gap", "1h", "readings further apart than this leave time that does not count")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one tank log")
	}
	if *speciesName == "" {
		return usagef("give --species")
	}
	s, err := species.Find(*speciesName)
	if err != nil {
		return usagef("--species: %v", err)
	}
	if !(*hours >= depuration.Hours && *hours <= 24*14) {
		return usagef("--hours: give a cycle from %d to 336 hours", depuration.Hours)
	}
	gap, err := hoursOption("gap", *gapText)
	if err != nil {
		return err
	}
	log, err := readTankLog(words[0])
	if err != nil {
		return err
	}
	run := depuration.Follow(log, s, *hours, gap)
	u := f.units
	stamp := func(t interface{ Format(string) string }) string { return t.Format(depuration.TimeLayout) }
	var findings []string
	last := log[len(log)-1].At
	if run.Ready.IsZero() {
		if run.Start.IsZero() {
			findings = append(findings, fmt.Sprintf("the water was still out of bounds when the log ended at %s",
				stamp(last)))
		} else {
			findings = append(findings, fmt.Sprintf("the log ends at %s with %s of the %s counted: the batch is "+
				"not done", stamp(last), units.Hours(run.Counted), units.Hours(*hours)))
		}
	}
	if f.json() {
		var breaches, gaps []map[string]any
		for _, b := range run.Breaches {
			doc := map[string]any{"from": stamp(b.From), "coldest_c": b.Coldest, "warmest_c": b.Warmest,
				"freshest": b.Freshest}
			if !b.To.IsZero() {
				doc["to"] = stamp(b.To)
			}
			breaches = append(breaches, doc)
		}
		for _, g := range run.Gaps {
			gaps = append(gaps, map[string]any{"from": stamp(g.From), "to": stamp(g.To)})
		}
		doc := map[string]any{"species": s.Key, "hours": *hours, "counted": fixed(run.Counted, 2), "breaches": breaches,
			"gaps": gaps, "findings": listOf(findings...)}
		if !run.Start.IsZero() {
			doc["clock_started"] = stamp(run.Start)
		}
		if !run.Ready.IsZero() {
			doc["ready"] = stamp(run.Ready)
		}
		return emit(c.out, doc, findings)
	}
	t := table{columns: []string{"what", "from", "to", "lasted", "detail"}}
	for _, b := range run.Breaches {
		to, lasted := "still out", ""
		if !b.To.IsZero() {
			to, lasted = stamp(b.To), units.Hours(b.To.Sub(b.From).Hours())
		}
		var why []string
		if b.Coldest < s.Depurate {
			why = append(why, "down to "+u.Write(b.Coldest, units.Temperature, 1))
		}
		if b.Warmest > depuration.Warmest {
			why = append(why, "up to "+u.Write(b.Warmest, units.Temperature, 1))
		}
		if b.Freshest < s.DepurateSalinity {
			why = append(why, "salinity down to "+num(b.Freshest, 1))
		}
		t.add("breach, clock restarted", stamp(b.From), to, lasted, joinWords(why))
	}
	for _, g := range run.Gaps {
		t.add("gap in the log, not counted", stamp(g.From), stamp(g.To), units.Hours(g.To.Sub(g.From).Hours()), "")
	}
	if len(t.rows) == 0 {
		t.say("The water stayed in bounds for %s and the log has no gaps.", s.Name)
	}
	if !run.Ready.IsZero() {
		t.say("The clock last started at %s; a cycle of %s was done at %s.", stamp(run.Start), units.Hours(*hours),
			stamp(run.Ready))
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// joinWords joins a short list with commas and a final and.
func joinWords(w []string) string {
	switch len(w) {
	case 0:
		return ""
	case 1:
		return w[0]
	}
	out := w[0]
	for _, x := range w[1 : len(w)-1] {
		out += ", " + x
	}
	return out + " and " + w[len(w)-1]
}
