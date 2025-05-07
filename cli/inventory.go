package cli

import (
	"sort"

	"github.com/craftbyte-dev/cultchworks/inventory"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("inventory", command{
		about:   "count the stock alive in each area by the grade it would sell at, with the spread of sizes in each lot",
		usage:   "cultchworks inventory RECORD.json [--on DATE] [--area A] [--format F] [--units U]",
		example: "cultchworks inventory examples/saltings.json --on 2025-01-31",
		run:     inventoryCommand,
	})
}

func inventoryCommand(c *call) error {
	fs := c.options()
	onText := fs.String("on", "", "the day to count on; the record's last day if not given")
	only := fs.String("area", "", "count one area only")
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
	if *only != "" {
		if _, ok := rec.Area(*only); !ok {
			return usagef("--area: %q is not in the record", *only)
		}
	}
	on, err := recordDay(*onText, rec)
	if err != nil {
		return err
	}
	type key struct{ area, species, grade string }
	type sum struct{ count, kg float64 }
	sums := map[key]*sum{}
	var keys []key
	order := map[string]int{}
	for i, a := range rec.Areas {
		order[a.Name] = i
	}
	ready := sum{}
	for _, l := range rec.Lots {
		if l.PlacedOn().After(on) {
			continue
		}
		s := l.On(on)
		sp, err := species.Find(l.Species)
		if err != nil || s.Alive < 1 || (*only != "" && s.Area != *only) {
			continue
		}
		for _, b := range inventory.Split(sp, s.Alive, s.Size) {
			k := key{s.Area, sp.Key, b.Grade}
			if sums[k] == nil {
				sums[k] = &sum{}
				keys = append(keys, k)
			}
			sums[k].count += b.Count
			sums[k].kg += b.Kg
			if b.Grade != inventory.Undersize {
				ready.count += b.Count
				ready.kg += b.Kg
			}
		}
	}
	rank := func(g string) string {
		if g == inventory.Undersize {
			return "~"
		}
		return g
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if order[a.area] != order[b.area] {
			return order[a.area] < order[b.area]
		}
		if a.species != b.species {
			return a.species < b.species
		}
		return rank(a.grade) < rank(b.grade)
	})
	u := f.units
	if f.json() {
		var rows []map[string]any
		for _, k := range keys {
			s := sums[k]
			rows = append(rows, map[string]any{"area": k.area, "species": k.species, "grade": k.grade,
				"count": fixed(s.count, 0), "kg": fixed(s.kg, 1)})
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "stock": rows, "ready_count": fixed(ready.count, 0),
			"ready_kg": fixed(ready.kg, 1)}, nil)
	}
	t := table{columns: []string{"area", "species", "grade", "count", "weight"}}
	total := sum{}
	for _, k := range keys {
		s := sums[k]
		if s.count < 0.5 {
			continue
		}
		t.add(k.area, k.species, k.grade, num(s.count, 0), u.Write(s.kg, units.Mass, 0))
		total.count += s.count
		total.kg += s.kg
	}
	where := "the farm"
	if *only != "" {
		where = *only
	}
	t.say("%s on %s: %s alive, %s; %s of it at a size to sell, %s.", capital(where), on.Format(dateLayout),
		num(total.count, 0), u.Tonnage(total.kg, 2), pct(ready.count/max(total.count, 1), 0), u.Tonnage(ready.kg, 2))
	t.say("Sizes spread %s about each lot's mean length.", pct(inventory.Spread, 0))
	return f.show(c.out, t)
}
