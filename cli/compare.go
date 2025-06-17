package cli

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/growth"
	"github.com/craftbyte-dev/cultchworks/sealog"
	"github.com/craftbyte-dev/cultchworks/spawning"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("compare", command{
		about: "grow the same seed in the water of two or more sites and rank them by the days it takes to reach size",
		usage: "cultchworks compare LOG.csv LOG.csv... --species S --seed SIZE --start DATE [--months N] [--to SIZE]\n" +
			"       [--names A,B,...] [--format F] [--units U]",
		example: "cultchworks compare examples/bay3-temps.csv examples/creek-temps.csv --species pacific --seed 12mm " +
			"--start 2025-04-01",
		run: compareCommand,
	})
}

// site is one log's water and what the seed does in it.
type site struct {
	name        string
	mean, low   float64 // C
	hi          float64
	degreeDays  float64 // above the species' lowest growing water
	reached     bool
	reaches     growth.Point
	ripe        time.Time
	lengthAtEnd float64
}

func compareCommand(c *call) error {
	fs := c.options()
	name := fs.String("species", "", "the shellfish grown")
	seedText := fs.String("seed", "", "the size it starts at, a shell length or a whole weight")
	startText := fs.String("start", "", "the day it goes out")
	months := fs.Int("months", 36, "the months to grow it for")
	toText := fs.String("to", "", "the size to grow it to; the species' market size if not given")
	namesText := fs.String("names", "", "the sites' names, in the order of the logs; the files' names if not given")
	f := formFlags(fs)
	logs, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(logs) < 2 || *name == "" || *seedText == "" || *startText == "" {
		return usagef("give two or more temperature logs, the --species, the --seed and the --start")
	}
	s, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	seed, err := shellSize("seed", *seedText, s)
	if err != nil {
		return err
	}
	start, err := date("start", *startText)
	if err != nil {
		return err
	}
	if *months < 1 || *months > 120 {
		return usagef("--months: grow for 1 to 120 months")
	}
	target := s.Market
	if *toText != "" {
		if target, err = shellSize("to", *toText, s); err != nil {
			return err
		}
	}
	if target <= seed {
		return usagef("--to: grow it to more than the %s it starts at", f.units.ShellLength(seed/1000))
	}
	names := make([]string, len(logs))
	for i, p := range logs {
		names[i] = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	}
	if *namesText != "" {
		if names, err = areaNames(*namesText); err != nil {
			return usagef("--names: give each site a name once")
		}
		if len(names) != len(logs) {
			return usagef("--names: %s for %s", count(len(names), "name"), count(len(logs), "log"))
		}
	}
	end := start.AddDate(0, *months, 0)
	var sites []site
	for i, p := range logs {
		w, _, err := waterFor("", p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		points, err := growth.Grow(s, seed, start, w, int(end.Sub(start).Hours()/24))
		if err != nil {
			return usagef("%v", err)
		}
		log, err := readSeaLog(p)
		if err != nil {
			return err
		}
		x := site{name: names[i], lengthAtEnd: points[len(points)-1].Length, low: 1e9, hi: -1e9}
		n := 0.0
		for _, m := range sealog.Months(log, s.Low, 12) {
			x.mean += m.Mean
			n++
			x.low, x.hi = min(x.low, m.Lo), max(x.hi, m.Hi)
			x.degreeDays += m.DegreeDays
		}
		x.mean /= n
		if at, err := growth.Reaches(points, target); err == nil {
			x.reached, x.reaches = true, at
		}
		if season, err := spawning.Follow(s, spawning.Days(sealog.Daily(log))); err == nil {
			x.ripe = season.Ripe
		}
		sites = append(sites, x)
	}
	sort.SliceStable(sites, func(i, j int) bool {
		a, b := sites[i], sites[j]
		if a.reached != b.reached {
			return a.reached
		}
		if a.reached {
			return a.reaches.Day.Before(b.reaches.Day)
		}
		return a.lengthAtEnd > b.lengthAtEnd
	})
	var findings []string
	for _, x := range sites {
		if !x.reached {
			findings = append(findings, fmt.Sprintf("at %s it does not reach %s in %s", x.name,
				f.units.ShellLength(target/1000), count(*months, "month")))
		}
	}
	u := f.units
	if f.json() {
		rows := []map[string]any{}
		for _, x := range sites {
			row := map[string]any{"site": x.name, "mean_c": fixed(x.mean, 2), "low_c": fixed(x.low, 2), "high_c": fixed(x.hi, 2),
				"degree_days": fixed(x.degreeDays, 0), "length_at_end_mm": fixed(x.lengthAtEnd, 1)}
			if x.reached {
				row["reaches"] = x.reaches.Day.Format(dateLayout)
				row["days"] = int(x.reaches.Day.Sub(start).Hours() / 24)
			}
			if !x.ripe.IsZero() {
				row["ripe"] = x.ripe.Format("01-02")
			}
			rows = append(rows, row)
		}
		return emit(c.out, map[string]any{"species": s.Key, "seed_mm": fixed(seed, 1), "target_mm": fixed(target, 1),
			"start": start.Format(dateLayout), "sites": rows, "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"site", "mean", "coldest", "warmest", "degree days", "reaches size", "days", "ripe by"}}
	for _, x := range sites {
		reaches, days := "not in "+count(*months, "month"), ""
		if x.reached {
			reaches = x.reaches.Day.Format(dateLayout)
			days = num(x.reaches.Day.Sub(start).Hours()/24, 0)
		}
		ripe := "never"
		if !x.ripe.IsZero() {
			ripe = x.ripe.Format("Jan 2")
		}
		t.add(x.name, u.Write(x.mean, units.Temperature, 1), u.Write(x.low, units.Temperature, 1), u.Write(x.hi, units.Temperature, 1),
			num(x.degreeDays*degreeScale(u), 0), reaches, days, ripe)
	}
	t.say("%s from %s, put out on %s and grown in each site's logged water to %s.", capital(s.Name), u.ShellLength(seed/1000),
		start.Format(dateLayout), u.ShellLength(target/1000))
	t.say("Degree days are above the %s it starts growing at; it ripens by the day given in the logged year.",
		u.Write(s.Low, units.Temperature, 0))
	if len(sites) > 1 && sites[0].reached && sites[1].reached {
		gain := sites[1].reaches.Day.Sub(sites[0].reaches.Day).Hours() / 24
		if gain > 0 {
			t.say("%s gets there %s sooner than %s.", sites[0].name, count(int(gain), "day"), sites[1].name)
		} else {
			t.say("%s and %s get there on the same day.", sites[0].name, sites[1].name)
		}
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
