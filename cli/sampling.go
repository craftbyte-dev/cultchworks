package cli

import (
	"fmt"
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
			"       [--site SITE.json --below HEIGHT [--least HOURS] [--day HH:MM-HH:MM]] [--weekends] [--format F]",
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
		seen := map[string]bool{}
		for _, a := range strings.Split(*areasText, ",") {
			a = strings.TrimSpace(a)
			if a == "" || seen[a] {
				return usagef("--areas: %q is empty or given twice", a)
			}
			seen[a] = true
			areas = append(areas, a)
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
	findings := missed(misses)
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

// missed gathers the periods with no day fit to go out into one finding each, naming the
// areas and tests left without a sample.
func missed(misses []sampling.Miss) []string {
	type gap struct {
		from, to     time.Time
		every        sampling.Every
		areas, tests []string
	}
	var gaps []*gap
	find := func(m sampling.Miss) *gap {
		for _, g := range gaps {
			if g.from.Equal(m.Period.From) && g.to.Equal(m.Period.To) {
				return g
			}
		}
		g := &gap{from: m.Period.From, to: m.Period.To, every: m.Period.Every}
		gaps = append(gaps, g)
		return g
	}
	add := func(list []string, x string) []string {
		for _, y := range list {
			if y == x {
				return list
			}
		}
		return append(list, x)
	}
	for _, m := range misses {
		g := find(m)
		g.areas, g.tests = add(g.areas, m.Area), add(g.tests, m.Test)
	}
	nouns := map[sampling.Every]string{sampling.Weekly: "week", sampling.Fortnightly: "fortnight", sampling.Monthly: "month"}
	out := make([]string, len(gaps))
	for i, g := range gaps {
		out[i] = fmt.Sprintf("no day fit to sample %s for %s in the %s from %s to %s", joinWords(g.areas), joinWords(g.tests),
			nouns[g.every], g.from.Format(dateLayout), g.to.AddDate(0, 0, -1).Format(dateLayout))
	}
	return out
}
