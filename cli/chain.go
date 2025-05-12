package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/craftbyte-dev/cultchworks/shelf"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("chain", command{
		about: "follow a consignment's temperature logger: how soon it was chilled, the time it spent warm, and the life it used",
		usage: "cultchworks chain LOG.csv --species S [--chill-within TIME] [--delivered \"DAY HH:MM\"] [--format F]\n" +
			"       [--units U]",
		example: "cultchworks chain examples/consignment.csv --species pacific",
		run:     chainCommand,
	})
}

func readLogger(path string) ([]shelf.Reading, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	rs, err := shelf.ReadLog(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rs, nil
}

func chainCommand(c *call) error {
	fs := c.options()
	speciesName := fs.String("species", "", "the shellfish in the consignment")
	withinText := fs.String("chill-within", "10h", "how soon after harvest they must be at or under 10 C")
	deliveredText := fs.String("delivered", "", "when the consignment was delivered; the last reading if not given")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one logger file")
	}
	if *speciesName == "" {
		return usagef("give --species")
	}
	s, err := species.Find(*speciesName)
	if err != nil {
		return usagef("--species: %v", err)
	}
	within, err := hoursOption("chill-within", *withinText)
	if err != nil {
		return err
	}
	rs, err := readLogger(words[0])
	if err != nil {
		return err
	}
	start, end := rs[0].At, rs[len(rs)-1].At
	if *deliveredText != "" {
		if end, err = stamp("delivered", *deliveredText); err != nil {
			return err
		}
		if end.Before(rs[len(rs)-1].At) {
			return usagef("--delivered comes before the last reading at %s", rs[len(rs)-1].At.Format(shelf.TimeLayout))
		}
	}
	used := shelf.Used(s, rs, end)
	under, over := shelf.Outside(rs, end, shelf.Coldest, shelf.Warmest)
	last := rs[len(rs)-1].Temp
	left := shelf.Left(s, used, last)
	chilled, ok := shelf.Chilled(rs, shelf.Warmest)
	u := f.units
	var findings []string
	switch {
	case !ok:
		findings = append(findings, fmt.Sprintf("the consignment never got to %s", u.Write(shelf.Warmest, units.Temperature, 0)))
	case chilled.At.Sub(start) > within:
		findings = append(findings, fmt.Sprintf("it took %s to chill to %s, over the %s allowed",
			units.Hours(chilled.At.Sub(start).Hours()), u.Write(shelf.Warmest, units.Temperature, 0), units.Hours(within.Hours())))
	}
	if ok {
		// Time warm after the first chill is a break in the chain; before it is the trip off the shore.
		_, rewarm := shelf.Outside(rs[indexAt(rs, chilled.At):], end, shelf.Coldest, shelf.Warmest)
		if rewarm > 0 {
			findings = append(findings, fmt.Sprintf("it warmed over %s again for %s after it was chilled",
				u.Write(shelf.Warmest, units.Temperature, 0), units.Hours(rewarm)))
		}
	}
	if under > 0 {
		findings = append(findings, fmt.Sprintf("%s under %s: chill injury", units.Hours(under),
			u.Write(shelf.Coldest, units.Temperature, 0)))
	}
	if used >= 1 {
		findings = append(findings, "it used all its life before it was delivered")
	}
	if f.json() {
		doc := map[string]any{"species": s.Key, "from": start.Format(shelf.TimeLayout), "to": end.Format(shelf.TimeLayout),
			"hours_over": fixed(over, 2), "hours_under": fixed(under, 2), "used": fixed(used, 4), "days_left": fixed(left, 2),
			"findings": listOf(findings...)}
		if ok {
			doc["chilled"] = chilled.At.Format(shelf.TimeLayout)
		}
		return emit(c.out, doc, findings)
	}
	lo, hi := rs[0].Temp, rs[0].Temp
	for _, r := range rs {
		lo, hi = min(lo, r.Temp), max(hi, r.Temp)
	}
	t := table{columns: []string{"figure", "value"}}
	t.add("logged", fmt.Sprintf("%s to %s, %s", start.Format(shelf.TimeLayout), end.Format(shelf.TimeLayout),
		units.Hours(end.Sub(start).Hours())))
	t.add("temperatures", u.Write(lo, units.Temperature, 1)+" to "+u.Write(hi, units.Temperature, 1))
	if ok {
		t.add("chilled", fmt.Sprintf("%s, %s after harvest", chilled.At.Format(shelf.TimeLayout),
			units.Hours(chilled.At.Sub(start).Hours())))
	} else {
		t.add("chilled", "never")
	}
	t.add("over "+u.Write(shelf.Warmest, units.Temperature, 0), units.Hours(over))
	t.add("life used", pct(used, 0))
	t.add("life left at "+u.Write(last, units.Temperature, 1), units.Hours(left*24))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// indexAt is the index of the reading at a time.
func indexAt(rs []shelf.Reading, at time.Time) int {
	for i, r := range rs {
		if r.At.Equal(at) {
			return i
		}
	}
	return 0
}
