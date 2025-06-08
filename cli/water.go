package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/sealog"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/svg"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("water", command{
		about:   "sum a sea temperature log month by month: means, extremes, growing days and the gaps in it",
		usage:   "cultchworks water LOG.csv [--species S] [--gap HOURS] [--svg FILE] [--format F] [--units U]",
		example: "cultchworks water examples/bay3-temps.csv --species pacific",
		run:     water,
	})
}

func readSeaLog(path string) ([]sealog.Reading, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	log, err := sealog.Read(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return log, nil
}

func water(c *call) error {
	fs := c.options()
	name := fs.String("species", "pacific", "count growing days above this species' lowest growing water")
	gapText := fs.String("gap", "12h", "a stretch longer than this with no reading is a finding")
	draw := fs.String("svg", "", "draw the daily means against the species' temperatures in a new SVG file")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one temperature log")
	}
	s, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	gap, err := units.Parse(*gapText, units.Duration)
	if err != nil || !(gap > 0) {
		return usagef("--gap: %q is not a length of time", *gapText)
	}
	log, err := readSeaLog(words[0])
	if err != nil {
		return err
	}
	months := sealog.Months(log, s.Low, gap)
	gaps := sealog.Gaps(log, gap)
	var findings []string
	for _, g := range gaps {
		findings = append(findings, fmt.Sprintf("no reading for %s from %s", units.Hours(g.Hours()), g.From.Format(sealog.TimeLayout)))
	}
	var means []string
	for _, m := range months {
		means = append(means, num(m.Mean, 1))
	}
	if *draw != "" {
		if err := drawTo(*draw, waterChart(log, s, f.units)); err != nil {
			return err
		}
	}
	if f.json() {
		var rows []map[string]any
		for _, m := range months {
			rows = append(rows, map[string]any{"month": m.Start.Format("2006-01"), "mean_c": fixed(m.Mean, 2),
				"low_c": fixed(m.Lo, 2), "high_c": fixed(m.Hi, 2), "readings": m.Readings, "hours": fixed(m.Hours, 1),
				"degree_days": fixed(m.DegreeDays, 1)})
		}
		return emit(c.out, map[string]any{"months": rows, "findings": listOf(findings...)}, findings)
	}
	u := f.units
	scale := degreeScale(u)
	t := table{columns: []string{"month", "mean", "low", "high", "readings", "degree days"}}
	total := 0.0
	for _, m := range months {
		t.add(m.Start.Format("2006-01"), u.Write(m.Mean, units.Temperature, 1), u.Write(m.Lo, units.Temperature, 1),
			u.Write(m.Hi, units.Temperature, 1), num(float64(m.Readings), 0), num(m.DegreeDays*scale, 0))
		total += m.DegreeDays * scale
	}
	t.say("%s from %s to %s; %s %s degree days above the %s %s starts growing at.", count(len(log), "reading"),
		log[0].At.Format(sealog.TimeLayout), log[len(log)-1].At.Format(sealog.TimeLayout), num(total, 0), u.Temperature,
		u.Write(s.Low, units.Temperature, 0), s.Name)
	if len(months) == 12 && months[0].Start.Month() == 1 {
		t.say("For grow: --water %s", strings.Join(means, ","))
	}
	if *draw != "" {
		t.say("Drew the daily means in %s.", *draw)
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// waterChart is the log's daily means, with the water a species stops growing in, grows
// fastest in and spawns in across them.
func waterChart(log []sealog.Reading, s species.Species, u units.System) svg.Chart {
	daily := sealog.Daily(log)
	days := make([]time.Time, 0, len(daily))
	for d := range daily {
		days = append(days, d)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
	line := make([]svg.Point, len(days))
	for i, d := range days {
		line[i] = svg.Point{At: d, V: inUnits(u, daily[d], units.Temperature)}
	}
	level := func(what string, c float64) svg.Level {
		return svg.Level{Name: what + " " + u.Write(c, units.Temperature, 0), V: inUnits(u, c, units.Temperature)}
	}
	return svg.Chart{Title: "Daily mean sea temperature", Unit: u.Unit(units.Temperature),
		Series: []svg.Series{{Name: "daily mean", Points: line}},
		Levels: []svg.Level{level(capital(s.Name)+" stops growing under", s.Low), level("grows fastest at", s.Best),
			level("spawns at", s.Spawns)}}
}

// degreeScale is how many of the system's degrees make a degree C, for degree days.
func degreeScale(u units.System) float64 {
	if u.Temperature == "F" {
		return 1.8
	}
	return 1
}
