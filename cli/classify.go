package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/cultchworks/classify"
)

func init() {
	register("classify", command{
		about:   "class each harvesting area A, B or C from its E. coli results over the last years",
		usage:   "cultchworks classify RESULTS.csv [--on DATE] [--years N] [--least N] [--format F]",
		example: "cultchworks classify examples/ecoli-results.csv --on 2025-02-28",
		run:     classifyCommand,
	})
}

func readResults(path string) ([]classify.Result, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	rs, err := classify.Read(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rs, nil
}

func classifyCommand(c *call) error {
	fs := c.options()
	onText := fs.String("on", "", "the day to class the areas on; the last result's day if not given")
	years := fs.Int("years", 3, "the years of results a class rests on")
	least := fs.Int("least", 24, "an area with fewer results than this is classed only for now")
	f := formFlags(fs)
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
