package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/tide"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("windows", command{
		about: "find the working windows on the trestles: the hours in the working day the water is below a level",
		usage: "cultchworks windows SITE.json --from DATE --below HEIGHT [--days N] [--day HH:MM-HH:MM] [--least HOURS]\n" +
			"       [--format F] [--units U]",
		example: "cultchworks windows examples/bay3-tide.json --from 2025-03-01 --days 7 --below 1.4m --least 2h",
		run:     windows,
	})
}

// workingDay reads the working hours of a day, such as 06:00-18:00.
func workingDay(text string) (time.Duration, time.Duration, error) {
	parts := strings.Split(text, "-")
	if len(parts) == 2 {
		a, errA := time.Parse("15:04", strings.TrimSpace(parts[0]))
		b, errB := time.Parse("15:04", strings.TrimSpace(parts[1]))
		if errA == nil && errB == nil && b.After(a) {
			return a.Sub(a.Truncate(24 * time.Hour)), b.Sub(b.Truncate(24 * time.Hour)), nil
		}
	}
	return 0, 0, usagef("--day: %q is not working hours like 06:00-18:00", text)
}

func windows(c *call) error {
	fs := c.options()
	fromText := fs.String("from", "", "the first day")
	days := fs.Int("days", 7, "the days to look over")
	belowText := fs.String("below", "", "the level the water must be under for the work, above chart datum")
	dayText := fs.String("day", "06:00-18:00", "the working hours")
	leastText := fs.String("least", "2h", "a working day with no window this long is a finding")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one site file")
	}
	if *fromText == "" || *belowText == "" {
		return usagef("give the day to look --from and the level to be --below")
	}
	from, err := date("from", *fromText)
	if err != nil {
		return err
	}
	if *days < 1 || *days > 366 {
		return usagef("--days: look over 1 to 366 days")
	}
	level, err := units.Parse(*belowText, units.Length)
	if err != nil {
		return usagef("--below: %v", err)
	}
	start, end, err := workingDay(*dayText)
	if err != nil {
		return err
	}
	least, err := units.Parse(*leastText, units.Duration)
	if err != nil || !(least >= 0) {
		return usagef("--least: %q is not a length of time", *leastText)
	}
	site, err := readSite(words[0])
	if err != nil {
		return err
	}
	var found []tide.Window
	var findings []string
	for d := 0; d < *days; d++ {
		day := from.AddDate(0, 0, d)
		ws := site.Below(day.Add(start), day.Add(end), level)
		best := 0.0
		for _, w := range ws {
			best = maxf(best, w.Hours())
		}
		if best < least {
			findings = append(findings, fmt.Sprintf("%s has no window of %s", day.Format("Mon 02 Jan"), units.Hours(least)))
		}
		found = append(found, ws...)
	}
	u := f.units
	if f.json() {
		var rows []map[string]any
		for _, w := range found {
			rows = append(rows, map[string]any{"from": w.From.Format(tide.TimeLayout), "to": w.To.Format(tide.TimeLayout),
				"hours": fixed(w.Hours(), 2), "lowest_m": fixed(w.Lowest, 2)})
		}
		return emit(c.out, map[string]any{"site": site.Name, "below_m": fixed(level, 2), "windows": rows,
			"findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"day", "from", "to", "hours", "lowest"}}
	total := 0.0
	for _, w := range found {
		t.add(w.From.Format("Mon 02 Jan"), w.From.Format("15:04"), w.To.Format("15:04"), num(w.Hours(), 1), u.Depth(w.Lowest))
		total += w.Hours()
	}
	t.say("%s of work with the water under %s at %s, %s to %s.", units.Hours(total), u.Depth(level), site.Name,
		strings.Split(*dayText, "-")[0], strings.Split(*dayText, "-")[1])
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
