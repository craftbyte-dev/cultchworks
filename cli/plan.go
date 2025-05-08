package cli

import (
	"fmt"

	"github.com/craftbyte-dev/cultchworks/forecast"
)

func init() {
	register("plan", command{
		about: "forecast when each lot reaches market length and what the harvest will be, month by month",
		usage: "cultchworks plan RECORD.json (--water T,...x12 | --log TEMPS.csv) [--on DATE] [--months N] [--loss PERCENT]\n" +
			"       [--format F] [--units U]",
		example: "cultchworks plan examples/saltings.json --log examples/bay3-temps.csv --on 2025-01-31",
		run:     planCommand,
	})
}

func planCommand(c *call) error {
	fs := c.options()
	waterText := fs.String("water", "", "twelve monthly sea temperatures, January first")
	logPath := fs.String("log", "", "a sea temperature log, for the monthly means")
	onText := fs.String("on", "", "the day to forecast from; the record's last day if not given")
	months := fs.Int("months", 18, "the months to look ahead")
	loss := fs.Float64("loss", 10, "the percent of the stock lost a year")
	f := formFlags(fs)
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
	if *waterText == "" && *logPath == "" {
		return usagef("give the water the stock grows in: --water or --log")
	}
	if *months < 1 || *months > 60 {
		return usagef("--months: look 1 to 60 months ahead")
	}
	if !(*loss >= 0 && *loss < 100) {
		return usagef("--loss: give a percent a year from 0 to under 100")
	}
	w, source, err := waterFor(*waterText, *logPath)
	if err != nil {
		return err
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	on, err := recordDay(*onText, rec)
	if err != nil {
		return err
	}
	days := int(on.AddDate(0, *months, 0).Sub(on).Hours() / 24)
	rs, err := forecast.For(rec, w, on, days, *loss/100)
	if err != nil {
		return err
	}
	ms := forecast.Months(rs)
	u := f.units
	if f.json() {
		var lots, by []map[string]any
		for _, r := range rs {
			doc := map[string]any{"lot": r.Lot.ID, "species": r.Species.Key, "area": r.Area, "now_mm": fixed(r.Now, 1)}
			if !r.Day.IsZero() {
				doc["ready"], doc["count"], doc["kg"] = r.Day.Format(dateLayout), fixed(r.Count, 0), fixed(r.Kg, 1)
			}
			lots = append(lots, doc)
		}
		for _, m := range ms {
			by = append(by, map[string]any{"month": m.Start.Format("2006-01"), "lots": m.Lots, "count": fixed(m.Count, 0),
				"kg": fixed(m.Kg, 1)})
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "months": *months, "lots": lots, "by_month": by}, nil)
	}
	t := table{columns: []string{"lot", "species", "area", "now", "market", "ready", "count then", "weight then"}}
	for _, r := range rs {
		ready, n, kg := fmt.Sprintf("not in %d months", *months), "", ""
		if !r.Day.IsZero() {
			ready, n, kg = r.Day.Format(dateLayout), num(r.Count, 0), u.Tonnage(r.Kg, 2)
		}
		t.add(r.Lot.ID, r.Species.Key, r.Area, u.ShellLength(r.Now/1000), u.ShellLength(r.Species.Market/1000), ready, n, kg)
	}
	t.say("Grown from each lot's last grading in %s, losing %s of the stock a year.", source, num(*loss, 0)+"%")
	for _, m := range ms {
		t.say("%s: %s, %s, %s.", m.Start.Format("Jan 2006"), count(m.Lots, "lot"), num(m.Count, 0), u.Tonnage(m.Kg, 2))
	}
	return f.show(c.out, t)
}
