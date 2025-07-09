package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/cultchworks/classify"
)

func init() {
	register("classify", command{
		about:   "class each harvesting area A, B or C from its E. coli results over the last years",
		usage:   "cultchworks classify RESULTS.csv [--on DATE] [--since DATE] [--years N] [--least N] [--format F]",
		example: "cultchworks classify examples/ecoli-results.csv --on 2025-02-28",
		run:     classifyCommand,
	})
}

func readResults(path string) ([]classify.Result, error) { return readFile(path, classify.Read) }

func classifyCommand(c *call) error {
	fs := c.options()
	onText := fs.String("on", "", "the day to class the areas on; the last result's day if not given")
	years := fs.Int("years", 3, "the years of results a class rests on")
	least := fs.Int("least", 24, "an area with fewer results than this is classed only for now")
	sinceText := fs.String("since", "", "class at every month's end from this day to --on, and show how each class held")
	f := formatFlag(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one results file")
	}
	if *years < 1 || *years > 10 {
		return usagef("--years: class on 1 to 10 years")
	}
	if *least < 1 {
		return usagef("--least: give at least 1")
	}
	all, err := readResults(words[0])
	if err != nil {
		return err
	}
	on := all[0].Day
	for _, r := range all {
		if r.Day.After(on) {
			on = r.Day
		}
	}
	if *onText != "" {
		if on, err = date("on", *onText); err != nil {
			return err
		}
	}
	if *sinceText != "" {
		since, err := date("since", *sinceText)
		if err != nil {
			return err
		}
		return classHistory(c, f, words[0], all, since, on, *years)
	}
	areas := classify.Window(all, on, *years)
	if len(areas) == 0 {
		return fmt.Errorf("%s has no result in the %s before %s", words[0], count(*years, "year"), on.Format(dateLayout))
	}
	var findings []string
	for _, a := range areas {
		if len(a.Results) < *least {
			findings = append(findings, fmt.Sprintf("%s has %s, under the %d a class needs", a.Name,
				count(len(a.Results), "result"), *least))
		}
		if a.Class.Name == "C" || a.Class.Name == classify.Prohibited.Name {
			findings = append(findings, fmt.Sprintf("%s is class %s: %s", a.Name, a.Class.Name, a.Class.Treatment))
		}
	}
	if f.json() {
		var rows []map[string]any
		for _, a := range areas {
			rows = append(rows, map[string]any{"area": a.Name, "class": a.Class.Name, "results": len(a.Results),
				"under_230": fixed(a.Under[0], 4), "under_4600": fixed(a.Under[1], 4), "worst": a.Worst.EColi,
				"worst_day": a.Worst.Day.Format(dateLayout)})
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "years": *years, "areas": rows,
			"findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"area", "class", "results", "under 230", "under 4600", "worst"}}
	for _, a := range areas {
		t.add(a.Name, a.Class.Name, num(float64(len(a.Results)), 0), pct(a.Under[0], 0), pct(a.Under[1], 0),
			fmt.Sprintf("%s on %s", num(a.Worst.EColi, 0), a.Worst.Day.Format(dateLayout)))
	}
	t.say("Classed on the %s of results to %s; E. coli in MPN a 100 g.", count(*years, "year"), on.Format(dateLayout))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// classHistory shows each area's class at every month end from one day to another, as
// the spells it held a class, and finds each time an area's class fell.
func classHistory(c *call, f *form, path string, all []classify.Result, since, on time.Time, years int) error {
	if since.After(on) {
		return usagef("--since: give a day before %s", on.Format(dateLayout))
	}
	if n := len(classify.MonthEnds(since, on)); n > classify.MaxMonths {
		return usagef("--since: class on at most %d month ends", classify.MaxMonths)
	}
	spells := classify.History(all, since, on, years)
	if len(spells) == 0 {
		return fmt.Errorf("%s has no result in the %s before any month end from %s to %s", path, count(years, "year"),
			since.Format(dateLayout), on.Format(dateLayout))
	}
	month := func(t time.Time) string { return t.Format("2006-01") }
	var findings []string
	for _, s := range spells {
		if s.Before.Name != "" && classify.Worse(s.Class, s.Before) {
			findings = append(findings, fmt.Sprintf("%s fell from class %s to %s by %s", s.Area, s.Before.Name,
				s.Class.Name, s.From.Format(dateLayout)))
		}
	}
	if f.json() {
		var rows []map[string]any
		for _, s := range spells {
			rows = append(rows, map[string]any{"area": s.Area, "class": s.Class.Name, "from": s.From.Format(dateLayout),
				"to": s.To.Format(dateLayout), "months": s.Months})
		}
		return emit(c.out, map[string]any{"since": since.Format(dateLayout), "on": on.Format(dateLayout), "years": years,
			"spells": rows, "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"area", "class", "from", "to", "months"}}
	for _, s := range spells {
		t.add(s.Area, s.Class.Name, month(s.From), month(s.To), num(float64(s.Months), 0))
	}
	t.say("Classed at each month's end from %s and on %s, each on the %s of results before it.", month(since),
		on.Format(dateLayout), count(years, "year"))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
