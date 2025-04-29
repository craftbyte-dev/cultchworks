package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/stocking"
)

func init() {
	register("info", command{
		about:   "show a farm record: each lot's stock alive, its size, its survival and its harvest, and each area's bags",
		usage:   "cultchworks info RECORD.json [--on DATE] [--format F] [--units U]",
		example: "cultchworks info examples/saltings.json --on 2025-01-31",
		run:     infoCommand,
	})
}

func readFarm(path string) (farm.Farm, error) {
	fh, err := os.Open(path)
	if err != nil {
		return farm.Farm{}, err
	}
	defer fh.Close()
	f, err := farm.Read(fh)
	if err != nil {
		return farm.Farm{}, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// lastDay is the latest day the record mentions, so a record read without --on shows
// where it stood when it was last written to.
func lastDay(f farm.Farm) time.Time {
	var last time.Time
	for _, l := range f.Lots {
		if d := l.PlacedOn(); d.After(last) {
			last = d
		}
		for _, e := range l.Events {
			if d := e.Day(); d.After(last) {
				last = d
			}
		}
	}
	return last
}

// recordDay reads --on, or takes the record's last day.
func recordDay(text string, f farm.Farm) (time.Time, error) {
	if text != "" {
		return date("on", text)
	}
	return lastDay(f), nil
}

// bagsFor is the bags a lot's oysters fill at their size, and false for stock not kept
// in bags or too small to bag.
func bagsFor(l farm.Lot, s farm.State) (int, bool) {
	sp, err := species.Find(l.Species)
	if err != nil || sp.Group != species.Oyster || s.Alive < 1 {
		return 0, false
	}
	p, err := stocking.For(sp, s.Alive, s.Size, 0)
	if err != nil {
		return 0, false
	}
	return p.Bags, true
}

func infoCommand(c *call) error {
	fs := c.options()
	onText := fs.String("on", "", "the day to show the record on; the last day it mentions if not given")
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
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	on, err := recordDay(*onText, rec)
	if err != nil {
		return err
	}
	u := f.units
	type areaSum struct {
		lots, alive, bags int
	}
	sums := map[string]*areaSum{}
	for _, a := range rec.Areas {
		sums[a.Name] = &areaSum{}
	}
	t := table{columns: []string{"lot", "species", "area", "placed", "alive", "size", "survival", "harvested"}}
	var lots []map[string]any
	for _, l := range rec.Lots {
		if l.PlacedOn().After(on) {
			continue
		}
		s := l.On(on)
		harvested := "none"
		if s.Harvested > 0 {
			harvested = fmt.Sprintf("%s, %s", num(float64(s.Harvested), 0), u.Tonnage(s.Kg, 2))
		}
		t.add(l.ID, l.Species, s.Area, l.Placed, num(float64(s.Alive), 0), u.ShellLength(s.Size/1000),
			pct(s.Survival(l.Count), 0), harvested)
		bags, bagged := bagsFor(l, s)
		if sum := sums[s.Area]; sum != nil && s.Alive > 0 {
			sum.lots++
			sum.alive += s.Alive
			sum.bags += bags
		}
		doc := map[string]any{"lot": l.ID, "species": l.Species, "area": s.Area, "placed": l.Placed, "alive": s.Alive,
			"size_mm": s.Size, "survival": fixed(s.Survival(l.Count), 4), "harvested": s.Harvested, "harvested_kg": s.Kg}
		if bagged {
			doc["bags"] = bags
		}
		lots = append(lots, doc)
	}
	if f.json() {
		var areas []map[string]any
		for _, a := range rec.Areas {
			sum := sums[a.Name]
			areas = append(areas, map[string]any{"area": a.Name, "class": a.Class, "lots": sum.lots, "alive": sum.alive,
				"bags": sum.bags, "room_bags": a.Bags()})
		}
		return emit(c.out, map[string]any{"farm": rec.Name, "on": on.Format(dateLayout), "areas": areas, "lots": lots},
			nil)
	}
	t.say("%s on %s.", rec.Name, on.Format(dateLayout))
	for _, a := range rec.Areas {
		sum := sums[a.Name]
		line := fmt.Sprintf("%s, class %s: %s alive in %s", a.Name, a.Class, num(float64(sum.alive), 0),
			count(sum.lots, "lot"))
		if a.Bags() > 0 {
			line += fmt.Sprintf(", %s of its %s bags", num(float64(sum.bags), 0), num(float64(a.Bags()), 0))
		}
		t.say("%s.", line)
	}
	return f.show(c.out, t)
}
