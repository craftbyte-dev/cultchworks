package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/cultchworks/sealog"
	"github.com/craftbyte-dev/cultchworks/spawning"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("spawning", command{
		about:   "follow a year of sea temperatures to when a species ripens and the spells of water it can spawn in",
		usage:   "cultchworks spawning LOG.csv --species S [--format F] [--units U]",
		example: "cultchworks spawning examples/bay3-temps.csv --species pacific",
		run:     spawningCommand,
	})
}

func spawningCommand(c *call) error {
	fs := c.options()
	name := fs.String("species", "", "the shellfish to follow")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 || *name == "" {
		return usagef("give one temperature log and the --species")
	}
	s, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	log, err := readSeaLog(words[0])
	if err != nil {
		return err
	}
	days := spawning.Days(sealog.Daily(log))
	season, err := spawning.Follow(s, days)
	if err != nil {
		return err
	}
	if f.json() {
		spells := []map[string]any{}
		for _, x := range season.Spells {
			spells = append(spells, map[string]any{"from": x.From.Format(dateLayout), "to": x.To.Format(dateLayout), "days": x.Days()})
		}
		doc := map[string]any{"species": s.Key, "degree_days": fixed(season.DegreeDays[len(days)-1], 1),
			"spells": spells, "missing_days": season.Missing}
		if !season.Ripe.IsZero() {
			doc["ripe"] = season.Ripe.Format(dateLayout)
		}
		return emit(c.out, doc, nil)
	}
	u := f.units
	scale := degreeScale(u)
	t := table{columns: []string{"month", "mean", "degree days", "by its end", "spawning days"}}
	type month struct {
		start          time.Time
		sum, dd, total float64
		n, warm        int
	}
	var months []*month
	for i, d := range days {
		key := time.Date(d.Day.Year(), d.Day.Month(), 1, 0, 0, 0, 0, time.UTC)
		if len(months) == 0 || !months[len(months)-1].start.Equal(key) {
			months = append(months, &month{start: key})
		}
		m := months[len(months)-1]
		m.sum += d.C
		m.n++
		m.dd += max(d.C-s.RipenAbove, 0)
		m.total = season.DegreeDays[i]
	}
	for _, x := range season.Spells {
		for d := x.From; !d.After(x.To); d = d.AddDate(0, 0, 1) {
			for _, m := range months {
				if m.start.Year() == d.Year() && m.start.Month() == d.Month() {
					m.warm++
				}
			}
		}
	}
	for _, m := range months {
		t.add(m.start.Format("2006-01"), u.Write(m.sum/float64(m.n), units.Temperature, 1), num(m.dd*scale, 0),
			num(m.total*scale, 0), num(float64(m.warm), 0))
	}
	t.say("%s ripens after %s degree days above %s and spawns in %s or warmer, %d days in a row.", capital(s.Name),
		num(s.Ripen*scale, 0), u.Write(s.RipenAbove, units.Temperature, 1), u.Write(s.Spawns, units.Temperature, 0), spawning.Run)
	if season.Ripe.IsZero() {
		t.say("It does not ripen: the log gives %s degree days.", num(season.DegreeDays[len(days)-1]*scale, 0))
	} else {
		t.say("Ripe on %s.", season.Ripe.Format(dateLayout))
		switch len(season.Spells) {
		case 0:
			t.say("The water never holds warm enough to spawn in after.")
		default:
			var parts []string
			for _, x := range season.Spells {
				parts = append(parts, fmt.Sprintf("%s to %s (%s)", x.From.Format(dateLayout), x.To.Format(dateLayout), count(x.Days(), "day")))
			}
			t.say("Spawning water %s.", joinWords(parts))
		}
	}
	if season.Missing > 0 {
		t.say("%s with no reading count no degree days and break a spell.", capital(count(season.Missing, "day")))
	}
	return f.show(c.out, t)
}
