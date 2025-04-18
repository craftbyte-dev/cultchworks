package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/cultchworks/feed"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("feed", command{
		about: "work out the algae culture to add to a larval tank for the day, or to feed a weight of spat",
		usage: "cultchworks feed --culture KEY=CELLS[@SHARE],... (--tank VOLUME --day N [--residual D] | --spat MASS\n" +
			"       [--share PERCENT]) [--format F] [--units U]",
		example: "cultchworks feed --tank 2000L --day 10 --residual 15 --culture iso=8e6,chaet=12e6",
		run:     feedCommand,
	})
}

// cultures reads a list such as iso=8e6@0.6,chaet=12e6@0.4: each alga, its cells a
// millilitre, and its share of the ration. Shares left out split what is left evenly.
func cultures(text string) ([]feed.Culture, error) {
	var out []feed.Culture
	given, open := 0.0, 0
	seen := map[string]bool{}
	for _, part := range strings.Split(text, ",") {
		key, rest, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			return nil, usagef("--culture: %q is not KEY=CELLS, such as iso=8e6", part)
		}
		a, err := feed.Find(key)
		if err != nil {
			return nil, usagef("--culture: %v", err)
		}
		if seen[a.Key] {
			return nil, usagef("--culture: %s is given twice", a.Key)
		}
		seen[a.Key] = true
		cellsText, shareText, shared := strings.Cut(rest, "@")
		cells, err := strconv.ParseFloat(strings.TrimSpace(cellsText), 64)
		if err != nil || !(cells >= 1e4 && cells <= 1e9) {
			return nil, usagef("--culture: %q is not a culture's cells a millilitre, 1e4 to 1e9", cellsText)
		}
		c := feed.Culture{Alga: a, Cells: cells, Share: math.NaN()}
		if shared {
			s, err := strconv.ParseFloat(strings.TrimSpace(shareText), 64)
			if err != nil || !(s > 0 && s <= 1) {
				return nil, usagef("--culture: %q is not a share from above 0 to 1", shareText)
			}
			c.Share = s
			given += s
		} else {
			open++
		}
		out = append(out, c)
	}
	if given > 1+1e-9 || (open == 0 && math.Abs(given-1) > 1e-6) {
		return nil, usagef("--culture: the shares come to %s, not 1", num(given, 2))
	}
	if open > 0 && given >= 1-1e-9 {
		return nil, usagef("--culture: the shares given leave nothing for the rest")
	}
	for i := range out {
		if math.IsNaN(out[i].Share) {
			out[i].Share = (1 - given) / float64(open)
		}
	}
	return out, nil
}

// cellCount writes a large count of cells in millions or billions.
func cellCount(n float64) string {
	if n >= 1e9 {
		return num(n/1e9, 1) + " bn"
	}
	return num(n/1e6, 1) + " m"
}

func feedCommand(c *call) error {
	fs := c.options()
	cultureText := fs.String("culture", "", "the cultures on hand, such as iso=8e6,chaet=12e6@0.4")
	tankText := fs.String("tank", "", "the larval tank's water, such as 2000L")
	day := fs.Int("day", -1, "the days since fertilisation")
	residual := fs.Float64("residual", 0, "the Isochrysis cells a microlitre still in the tank")
	spatText := fs.String("spat", "", "the live weight of spat to feed, such as 5kg")
	share := fs.Float64("share", feed.DailyShare*100, "the spat's ration a day, percent of their live weight in dry algae")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *cultureText == "" {
		return usagef("give --culture")
	}
	cs, err := cultures(*cultureText)
	if err != nil {
		return err
	}
	if (*tankText == "") == (*spatText == "") {
		return usagef("give --tank for larvae or --spat for spat, one of them")
	}
	u := f.units
	var ds []feed.Dose
	var findings []string
	var about string
	doc := map[string]any{}
	if *tankText != "" {
		m3, err := quantity("tank", *tankText, units.Volume)
		if err != nil {
			return err
		}
		if *day < 0 || *day > 60 {
			return usagef("--day: give the days since fertilisation, 0 to 60")
		}
		if !(*residual >= 0 && *residual <= 1000) {
			return usagef("--residual: give the cells a microlitre left, 0 to 1000")
		}
		litres := m3 * 1000
		ds = feed.ForLarvae(litres, *day, *residual, cs)
		target := feed.Density(*day)
		about = fmt.Sprintf("Day %d larvae in %s: fed to %s Isochrysis cells a microlitre, %s left from the last feed.",
			*day, u.Write(m3, units.Volume, 0), num(target, 0), num(*residual, 0))
		doc["target_cells_ul"], doc["tank_l"] = target, litres
		added := 0.0
		for _, d := range ds {
			added += d.Litres
		}
		if added > litres*0.1 {
			findings = append(findings, fmt.Sprintf("%s of culture is over a tenth of the tank: thicker cultures or a "+
				"water change", u.Write(added/1000, units.Volume, 0)))
		}
		if *residual > target {
			findings = append(findings, fmt.Sprintf("%s cells a microlitre are left, over the %s fed to: the larvae "+
				"are not eating; check them", num(*residual, 0), num(target, 0)))
		}
	} else {
		kg, err := quantity("spat", *spatText, units.Mass)
		if err != nil {
			return err
		}
		if !(*share > 0 && *share <= 20) {
			return usagef("--share: give a ration from above 0 to 20 percent")
		}
		ds = feed.ForSpat(kg, *share/100, cs)
		about = fmt.Sprintf("%s of spat at %s%% of their live weight a day: %s of dry algae.", u.Write(kg, units.Mass, 1),
			num(*share, 1), u.Write(kg**share/100, units.Mass, 2))
		doc["spat_kg"], doc["share_percent"] = kg, *share
	}
	if f.json() {
		var list []map[string]any
		for _, d := range ds {
			list = append(list, map[string]any{"alga": d.Culture.Alga.Key, "share": fixed(d.Culture.Share, 4),
				"culture_cells_ml": d.Culture.Cells, "cells": d.Cells, "litres": fixed(d.Litres, 2)})
		}
		doc["doses"], doc["findings"] = list, listOf(findings...)
		return emit(c.out, doc, findings)
	}
	t := table{columns: []string{"alga", "share", "culture", "cells to add", "culture to add"}}
	for _, d := range ds {
		t.add(d.Culture.Alga.Name, pct(d.Culture.Share, 0), cellCount(d.Culture.Cells)+"/mL", cellCount(d.Cells),
			u.Write(d.Litres/1000, units.Volume, 1))
	}
	t.say("%s", about)
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
