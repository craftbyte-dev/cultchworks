package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/cultchworks/tide"
)

func init() {
	register("tide", command{
		about:   "predict a site's high and low waters from its harmonic constituents",
		usage:   "cultchworks tide SITE.json --from DATE [--days N] [--format F] [--units U]",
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
	turns := site.Turns(from, from.AddDate(0, 0, *days))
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
			kind, hi = "high", maxf(hi, x.Height)
		} else {
			lo = minf(lo, x.Height)
		}
		t.add(x.At.Format("Mon 02 Jan"), x.At.Format("15:04"), kind, u.Depth(x.Height))
	}
	t.say("%s, heights above chart datum.", site.Name)
	if hi > lo {
		t.say("The biggest range over %s is %s.", count(*days, "day"), u.Depth(hi-lo))
	}
	return f.show(c.out, t)
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
