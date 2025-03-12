package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/cultchworks/grading"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("grade", command{
		about:   "sum a grading sheet by grade: counts, weights, the mean animal and the share, and check the graders",
		usage:   "cultchworks grade SHEET.csv --species S [--batch B] [--dead SHARE] [--format F] [--units U]",
		example: "cultchworks grade examples/b24-07-grading.csv --species pacific",
		run:     gradeCommand,
	})
}

// share reads a share written as a percentage, such as 5%, or as a fraction.
func share(flag, text string) (float64, error) {
	t := strings.TrimSpace(text)
	div := 1.0
	if strings.HasSuffix(t, "%") {
		t, div = strings.TrimSpace(strings.TrimSuffix(t, "%")), 100
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || !(v/div >= 0 && v/div <= 1) {
		return 0, usagef("--%s: %q is not a share from 0 to 100%%", flag, text)
	}
	return v / div, nil
}

func readLots(path string) ([]grading.Lot, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	lots, err := grading.Read(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return lots, nil
}

func gradeCommand(c *call) error {
	fs := c.options()
	name := fs.String("species", "", "the shellfish graded")
	batch := fs.String("batch", "", "sum only this batch")
	deadText := fs.String("dead", "5%", "dead above this share of the count is a finding")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one grading sheet")
	}
	if *name == "" {
		return usagef("give the --species graded")
	}
	s, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	deadLimit, err := share("dead", *deadText)
	if err != nil {
		return err
	}
	lots, err := readLots(words[0])
	if err != nil {
		return err
	}
	if *batch != "" {
		var kept []grading.Lot
		for _, l := range lots {
			if l.Batch == *batch {
				kept = append(kept, l)
			}
		}
		if len(kept) == 0 {
			return fmt.Errorf("%s has no rows of batch %s", words[0], *batch)
		}
		lots = kept
	}
	totals := grading.Sum(lots, s)
	all, live := 0, 0
	for _, t := range totals {
		all += t.Count
		if t.Grade != grading.Dead {
			live += t.Count
		}
	}
	var findings []string
	for _, t := range totals {
		lo, hi, ok := grading.Bounds(s, t.Grade)
		switch {
		case t.Grade == grading.Under || t.Grade == grading.Dead:
		case !ok:
			findings = append(findings, fmt.Sprintf("%s is not a grade %s sells by", t.Grade, s.Name))
		case t.Mean() < lo || (hi > 0 && t.Mean() >= hi):
			findings = append(findings, fmt.Sprintf("grade %s averages %s, outside its %s", t.Grade, f.units.Each(t.Mean()/1000),
				band(f.units, lo, hi)))
		}
	}
	dead := all - live
	if all > 0 && float64(dead) > deadLimit*float64(all) {
		findings = append(findings, fmt.Sprintf("%s of the count was dead, over the %s allowed", pct(float64(dead)/float64(all), 1),
			pct(deadLimit, 1)))
	}
	if f.json() {
		var rows []map[string]any
		for _, t := range totals {
			rows = append(rows, map[string]any{"grade": t.Grade, "count": t.Count, "kg": fixed(t.Kg, 1),
				"mean_g": fixed(t.Mean(), 1), "share": fixed(float64(t.Count)/float64(all), 4)})
		}
		return emit(c.out, map[string]any{"species": s.Key, "grades": rows, "count": all, "findings": listOf(findings...)},
			listOf(findings...))
	}
	u := f.units
	t := table{columns: []string{"grade", "count", "weight", "mean", "share"}}
	kg := 0.0
	for _, g := range totals {
		t.add(g.Grade, num(float64(g.Count), 0), u.Write(g.Kg, units.Mass, 1), u.Each(g.Mean()/1000),
			pct(float64(g.Count)/float64(all), 1))
		kg += g.Kg
	}
	t.say("%s %s graded from %s, %s in all.", num(float64(all), 0), s.Name+"s", count(len(lots), "lot"),
		u.Write(kg, units.Mass, 0))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// band writes a grade's weights: from its lightest, up to the next grade's where there is
// one.
func band(u units.System, lo, hi float64) string {
	if hi < 0 {
		return "from " + u.Each(lo/1000)
	}
	return u.Each(lo/1000) + " to " + u.Each(hi/1000)
}
