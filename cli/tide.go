package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/craftbyte-dev/cultchworks/svg"
	"github.com/craftbyte-dev/cultchworks/tide"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("tide", command{
		about:   "predict a site's high and low waters from its harmonic constituents",
		usage:   "cultchworks tide SITE.json --from DATE [--days N] [--svg FILE] [--format F] [--units U]",
		example: "cultchworks tide examples/bay3-tide.json --from 2025-03-01 --days 2",
		run:     tideCommand,
	})
}

func readSite(path string) (tide.Site, error) {
	fh, err := os.Open(path)
	if err != nil {
		return tide.Site{}, err
	}
	defer fh.Close()
	s, err := tide.Read(fh)
	if err != nil {
		return tide.Site{}, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

func tideCommand(c *call) error {
	fs := c.options()
	fromText := fs.String("from", "", "the first day")
	days := fs.Int("days", 1, "the days to predict")
	draw := fs.String("svg", "", "draw the curve with its high and low waters in a new SVG file")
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
	if *fromText == "" {
		return usagef("give the day to predict --from")
	}
	from, err := date("from", *fromText)
	if err != nil {
		return err
	}
	if *days < 1 || *days > 366 {
		return usagef("--days: predict 1 to 366 days")
	}
	site, err := readSite(words[0])
	if err != nil {
		return err
	}
	to := from.AddDate(0, 0, *days)
	turns := site.Turns(from, to)
	if *draw != "" {
		if err := drawTo(*draw, tideChart(site, turns, from, to, f.units)); err != nil {
			return err
		}
	}
	if f.json() {
		var rows []map[string]any
		for _, t := range turns {
			rows = append(rows, map[string]any{"at": t.At.Format(tide.TimeLayout), "height_m": fixed(t.Height, 2), "high": t.High})
		}
		return emit(c.out, map[string]any{"site": site.Name, "turns": rows}, nil)
	}
	u := f.units
	t := table{columns: []string{"day", "time", "water", "height"}}
	hi, lo := -1e9, 1e9
	for _, x := range turns {
		kind := "low"
		if x.High {
			kind, hi = "high", max(hi, x.Height)
		} else {
			lo = min(lo, x.Height)
		}
		t.add(x.At.Format("Mon 02 Jan"), x.At.Format("15:04"), kind, u.Depth(x.Height))
	}
	t.say("%s, heights above chart datum.", site.Name)
	if hi > lo {
		t.say("The biggest range over %s is %s.", count(*days, "day"), u.Depth(hi-lo))
	}
	if *draw != "" {
		t.say("Drew the curve in %s.", *draw)
	}
	return f.show(c.out, t)
}

// tideChart is the curve every ten minutes, its turns marked with their times, and the
// mean level across it.
func tideChart(site tide.Site, turns []tide.Turn, from, to time.Time, u units.System) svg.Chart {
	var curve []svg.Point
	for at := from; !at.After(to); at = at.Add(10 * time.Minute) {
		curve = append(curve, svg.Point{At: at, V: inUnits(u, site.Height(at), units.Length)})
	}
	ch := svg.Chart{Title: site.Name + ", height above chart datum", Unit: u.Unit(units.Length),
		Series: []svg.Series{{Name: "predicted height", Points: curve}},
		Levels: []svg.Level{{Name: "mean level", V: inUnits(u, site.Mean, units.Length)}}}
	if len(turns) <= 60 {
		for _, x := range turns {
			ch.Marks = append(ch.Marks, svg.Mark{Point: svg.Point{At: x.At, V: inUnits(u, x.Height, units.Length)},
				Label: x.At.Format("15:04")})
		}
	}
	return ch
}
