package cli

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/sampling"
	"github.com/craftbyte-dev/cultchworks/tide"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("sampling", command{
		about: "plan the E. coli, biotoxin and algae samples each area needs, on working days the tide allows",
		usage: "cultchworks sampling (--areas A,B | --record RECORD.json) --from DATE --to DATE\n" +
			"       [--site SITE.json --below HEIGHT [--least HOURS] [--day HH:MM-HH:MM]] [--weekends] [--format F] [--units U]",
		example: "cultchworks sampling --record examples/saltings.json --from 2025-04-01 --to 2025-05-01 " +
			"--site examples/bay3-tide.json --below 1.6m",
		run: samplingCommand,
	})
}

func samplingCommand(c *call) error {
	fs := c.options()
	areasText := fs.String("areas", "", "the areas to sample, by name, comma separated")
	recordPath := fs.String("record", "", "a farm record, to sample each of its areas open to harvest")
	fromText := fs.String("from", "", "the first day of the plan")
	toText := fs.String("to", "", "the day the plan runs up to, not itself planned")
	sitePath := fs.String("site", "", "the tide site, to go out only on days with a low water to sample at")
	belowText := fs.String("below", "", "the level the water must be under to reach the beds")
	leastText := fs.String("least", "1h", "the shortest low water worth going out for")
	dayText := fs.String("day", "06:00-18:00", "the working hours")
	weekends := fs.Bool("weekends", false, "sample on Saturdays and Sundays too")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if (*areasText == "") == (*recordPath == "") {
		return usagef("give the --areas or a --record, one of them")
	}
	if *fromText == "" || *toText == "" {
		return usagef("give the days the plan runs --from and --to")
	}
	from, err := date("from", *fromText)
	if err != nil {
		return err
	}
	to, err := date("to", *toText)
	if err != nil {
		return err
	}
	if !to.After(from) || to.Sub(from).Hours()/24 > sampling.MaxDays {
		return usagef("--to: plan from 1 to %d days after --from", sampling.MaxDays)
	}
	var areas []string
	if *areasText != "" {
		if areas, err = areaNames(*areasText); err != nil {
			return err
		}
	} else {
		rec, err := readFarm(*recordPath)
		if err != nil {
			return err
		}
		for _, a := range rec.Areas {
			if a.Class != "prohibited" {
				areas = append(areas, a.Name)
			}
		}
		if len(areas) == 0 {
			return usagef("--record: %s has no area open to harvest", *recordPath)
		}
	}
	var site tide.Site
	var level, least float64
	var start, end time.Duration
	if *sitePath != "" {
		if *belowText == "" {
			return usagef("--site needs the level to be --below")
		}
		if level, err = units.Parse(*belowText, units.Length); err != nil {
			return usagef("--below: %v", err)
		}
		if least, err = units.Parse(*leastText, units.Duration); err != nil || !(least > 0) {
			return usagef("--least: %q is not a length of time", *leastText)
		}
		if start, end, err = workingDay(*dayText); err != nil {
			return err
		}
		if site, err = readSite(*sitePath); err != nil {
			return err
		}
	} else if *belowText != "" {
		return usagef("--below needs a tide --site")
	}
	// lows keeps each day's best window, which every area shares.
	lows := map[time.Time]tide.Window{}
	good := func(day time.Time, _ string) bool {
		if wd := day.Weekday(); !*weekends && (wd == time.Saturday || wd == time.Sunday) {
			return false
		}
		if *sitePath == "" {
			return true
		}
		w, ok := lows[day]
		if !ok {
			for _, x := range site.Below(day.Add(start), day.Add(end), level) {
				if x.Hours() > w.Hours() {
					w = x
				}
			}
			lows[day] = w
		}
		return w.Hours() >= least
	}
	visits, misses, err := sampling.Plan(areas, from, to, sampling.Rules, good)
	if err != nil {
		return usagef("%v", err)
	}
	findings := missed(misses, "no day fit to sample")
	if f.json() {
		rows := []map[string]any{}
		for _, v := range visits {
			row := map[string]any{"day": v.Day.Format(dateLayout), "area": v.Area, "tests": v.Tests}
			if w, ok := lows[v.Day]; ok {
				row["low_water"] = map[string]string{"from": w.From.Format("15:04"), "to": w.To.Format("15:04")}
			}
			rows = append(rows, row)
		}
		return emit(c.out, map[string]any{"visits": rows, "samples": sampling.Samples(visits), "findings": listOf(findings...)},
			findings)
	}
	cols := []string{"day", "area", "samples"}
	if *sitePath != "" {
		cols = append(cols, "low water")
	}
	t := table{columns: cols}
	for _, v := range visits {
		row := []string{v.Day.Format("Mon 02 Jan"), v.Area, strings.Join(v.Tests, ", ")}
		if w, ok := lows[v.Day]; ok {
			row = append(row, w.From.Format("15:04")+" to "+w.To.Format("15:04"))
		}
		t.add(row...)
	}
	days := map[time.Time]bool{}
	for _, v := range visits {
		days[v.Day] = true
	}
	t.say("%s on %s to %s %s from %s up to %s.", count(sampling.Samples(visits), "sample"), count(len(days), "day"),
		count(len(areas), "area"), "("+strings.Join(areas, ", ")+")", from.Format(dateLayout), to.Format(dateLayout))
	if *sitePath != "" {
		day := time.Time{}
		t.say("Each on a day with %s under %s at %s between %s and %s.", units.Hours(least), f.units.Depth(level), site.Name,
			day.Add(start).Format("15:04"), day.Add(end).Format("15:04"))
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// missed gathers the misses in each period into one finding, naming the areas and tests
// left without a sample after the lead given.
func missed(misses []sampling.Miss, lead string) []string {
	// First the tests each area went without in each period, then the areas that went
	// without the same tests in the same period share a line: a line never names an area
	// with a test it did have.
	type gap struct {
		period       sampling.Period
		areas, tests []string
	}
	var each []*gap
	byArea := map[string]*gap{}
	for _, m := range misses {
		k := m.Area + "\x00" + m.Period.From.Format(dateLayout) + m.Period.To.Format(dateLayout)
		g := byArea[k]
		if g == nil {
			g = &gap{period: m.Period, areas: []string{m.Area}}
			byArea[k] = g
			each = append(each, g)
		}
		if !slices.Contains(g.tests, m.Test) {
			g.tests = append(g.tests, m.Test)
		}
	}
	var lines []*gap
	byTests := map[string]*gap{}
	for _, g := range each {
		k := strings.Join(g.tests, "\x00") + "\x00" + g.period.From.Format(dateLayout) + g.period.To.Format(dateLayout)
		if l := byTests[k]; l != nil {
			l.areas = append(l.areas, g.areas...)
			continue
		}
		byTests[k] = g
		lines = append(lines, g)
	}
	nouns := map[sampling.Every]string{sampling.Weekly: "week", sampling.Fortnightly: "fortnight", sampling.Monthly: "month"}
	out := make([]string, len(lines))
	for i, g := range lines {
		out[i] = fmt.Sprintf("%s %s for %s in the %s from %s to %s", lead, joinWords(g.areas), joinWords(g.tests),
			nouns[g.period.Every], g.period.From.Format(dateLayout), g.period.To.AddDate(0, 0, -1).Format(dateLayout))
	}
	return out
}
