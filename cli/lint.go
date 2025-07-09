package cli

import (
	"fmt"

	"github.com/craftbyte-dev/cultchworks/farm"
)

func init() {
	register("lint", command{
		about:   "check a farm record for every problem in it; with --strict, add what is worth a look on the farm",
		usage:   "cultchworks lint RECORD.json [--strict] [--on DATE] [--format F]",
		example: "cultchworks lint --strict examples/saltings.json",
		run:     lintCommand,
	})
}

// overfull lists the areas whose lots fill more bags than their trestles hold on a day.
func overfull(rec farm.Farm, on interface{ Format(string) string }, states map[string]farm.State) []farm.Problem {
	bags := map[string]int{}
	for _, l := range rec.Lots {
		s, ok := states[l.ID]
		if !ok {
			continue
		}
		if n, bagged := bagsFor(l, s); bagged {
			bags[s.Area] += n
		}
	}
	var out []farm.Problem
	for _, a := range rec.Areas {
		if a.Bags() > 0 && bags[a.Name] > a.Bags() {
			out = append(out, farm.Problem{Where: fmt.Sprintf("area %q", a.Name), What: fmt.Sprintf(
				"%d bags of oysters on %s, over the %d its trestles hold", bags[a.Name], on.Format(dateLayout), a.Bags())})
		}
	}
	return out
}

func lintCommand(c *call) error {
	fs := c.options()
	strict := fs.Bool("strict", false, "add advice: stale lots, harvests from class C, market oysters left ungraded, full areas")
	onText := fs.String("on", "", "the day the strict advice is for; the record's last day if not given")
	f := formatFlag(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	on, err := recordDay(*onText, rec)
	if err != nil {
		return err
	}
	problems := farm.Check(rec)
	var advice []farm.Problem
	if *strict && len(problems) == 0 {
		advice = farm.Advice(rec, on)
		states := map[string]farm.State{}
		for _, l := range rec.Lots {
			if !l.PlacedOn().After(on) {
				states[l.ID] = l.On(on)
			}
		}
		advice = append(advice, overfull(rec, on, states)...)
	}
	var findings []string
	for _, p := range append(problems, advice...) {
		findings = append(findings, p.String())
	}
	if f.json() {
		list := func(ps []farm.Problem) []map[string]string {
			out := []map[string]string{}
			for _, p := range ps {
				out = append(out, map[string]string{"where": p.Where, "what": p.What})
			}
			return out
		}
		return emit(c.out, map[string]any{"problems": list(problems), "advice": list(advice),
			"findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"where", "what", "kind"}}
	for _, p := range problems {
		t.add(p.Where, p.What, "problem")
	}
	for _, p := range advice {
		t.add(p.Where, p.What, "advice")
	}
	switch {
	case len(findings) == 0 && *strict:
		t = table{}
		t.say("%s: no problems, and nothing to look at on %s.", rec.Name, on.Format(dateLayout))
	case len(findings) == 0:
		t = table{}
		t.say("%s: no problems in %s and %s.", rec.Name, count(len(rec.Areas), "area"), count(len(rec.Lots), "lot"))
	case *strict && len(problems) > 0:
		t.check("%s; strict advice waits until they are put right", count(len(problems), "problem"))
	case len(problems) == 0:
		t.check("no problems, but %s", count(len(advice), "piece")+" of advice")
	default:
		t.check("%s", count(len(problems), "problem"))
	}
	return f.show(c.out, t)
}
