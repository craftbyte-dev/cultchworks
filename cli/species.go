package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("species", command{
		about:   "list the shellfish grown, or show one's growth, sizes, salinity and purifying water",
		usage:   "cultchworks species [NAME] [--format F] [--units U]",
		example: "cultchworks species pacific",
		run:     speciesCommand,
	})
}

func speciesCommand(c *call) error {
	fs := c.options()
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	u := f.units
	if len(words) == 0 {
		all := species.All()
		if f.json() {
			var list []map[string]any
			for _, s := range all {
				list = append(list, speciesDoc(s))
			}
			return emit(c.out, list, nil)
		}
		t := table{columns: []string{"key", "name", "sold from", "grows", "salinity", "purify above"}}
		for _, s := range all {
			t.add(s.Key, s.Name, u.ShellLength(s.Market/1000), growBand(u, s), salinityBand(s),
				u.Write(s.Depurate, units.Temperature, 0))
		}
		return f.show(c.out, t)
	}
	s, err := species.Find(strings.Join(words, " "))
	if err != nil {
		return usagef("%v", err)
	}
	if f.json() {
		return emit(c.out, speciesDoc(s), nil)
	}
	t := table{columns: []string{"figure", "value"}}
	t.add("grows", growBand(u, s)+", best at "+u.Write(s.Best, units.Temperature, 0))
	t.add("grows towards", fmt.Sprintf("%s, %s of the way a year at its best", u.ShellLength(s.LInf/1000), pct(1-math.Exp(-s.K), 0)))
	t.add("sold from", fmt.Sprintf("%s, about %s", u.ShellLength(s.Market/1000), u.Each(s.Weight(s.Market)/1000)))
	t.add("salinity", salinityBand(s))
	t.add("spawns from", u.Write(s.Spawns, units.Temperature, 0))
	t.add("ripens after", fmt.Sprintf("%s degree days above %s", num(s.Ripen*degreeScale(u), 0),
		u.Write(s.RipenAbove, units.Temperature, 1)))
	t.add("purify above", u.Write(s.Depurate, units.Temperature, 0))
	t.add("purify from", "salinity "+num(s.DepurateSalinity, 1))
	for _, g := range s.Grades {
		t.add("grade "+g.Name, "from "+u.Each(g.Min/1000))
	}
	t.say("%s, %s: a%s.", s.Name, s.Latin, map[species.Group]string{species.Oyster: "n oyster",
		species.Mussel: " mussel", species.Clam: " clam"}[s.Group])
	return f.show(c.out, t)
}

func growBand(u units.System, s species.Species) string {
	return u.Write(s.Low, units.Temperature, 0) + " to " + u.Write(s.High, units.Temperature, 0)
}

func salinityBand(s species.Species) string {
	return num(s.SalinityLow, 0) + " to " + num(s.SalinityHigh, 0)
}

func speciesDoc(s species.Species) map[string]any {
	grades := []map[string]any{}
	for _, g := range s.Grades {
		grades = append(grades, map[string]any{"grade": g.Name, "from_g": g.Min})
	}
	return map[string]any{"key": s.Key, "name": s.Name, "latin": s.Latin, "group": string(s.Group),
		"grows_c": []float64{s.Low, s.Best, s.High}, "length_inf_mm": s.LInf, "k_per_year": s.K,
		"market_mm": s.Market, "market_g": fixed(s.Weight(s.Market), 1), "salinity": []float64{s.SalinityLow, s.SalinityHigh},
		"purify_above_c": s.Depurate, "purify_salinity_from": s.DepurateSalinity, "spawns_c": s.Spawns, "ripen_degree_days": s.Ripen, "ripen_above_c": s.RipenAbove, "grades": grades}
}
