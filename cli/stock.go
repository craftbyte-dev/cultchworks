package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/stocking"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("stock", command{
		about:   "work out the bags and trestles, the rope or the ground a batch takes at its size",
		usage:   "cultchworks stock --species S --count N --size SIZE [--per-bag N] [--format F] [--units U]",
		example: "cultchworks stock --species pacific --count 120000 --size 22mm",
		run:     stock,
	})
}

func stock(c *call) error {
	fs := c.options()
	name := fs.String("species", "", "the shellfish stocked")
	n := fs.Int("count", 0, "the animals in the batch")
	sizeText := fs.String("size", "", "their size, a shell length or a whole weight")
	perBag := fs.Int("per-bag", 0, "the oysters the farm puts in a bag; the mesh's own if not given")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *name == "" || *n == 0 || *sizeText == "" {
		return usagef("give the --species, the --count and the --size")
	}
	s, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	mm, err := shellSize("size", *sizeText, s)
	if err != nil {
		return err
	}
	p, err := stocking.For(s, *n, mm, *perBag)
	if err != nil {
		return usagef("%v", err)
	}
	u := f.units
	var findings []string
	if p.BagKg > stocking.BagKg {
		findings = append(findings, fmt.Sprintf("a bag of %d weighs %s, over the %s a trestle and a back can take", p.PerBag,
			u.Write(p.BagKg, units.Mass, 1), u.Write(stocking.BagKg, units.Mass, 0)))
	}
	if f.json() {
		doc := map[string]any{"species": s.Key, "count": p.Count, "length_mm": fixed(p.Length, 1), "kg": fixed(p.Kg, 1),
			"findings": listOf(findings...)}
		switch s.Group {
		case species.Oyster:
			doc["mesh_mm"], doc["per_bag"], doc["bags"], doc["bag_kg"] = p.Mesh.Mm, p.PerBag, p.Bags, fixed(p.BagKg, 2)
			doc["trestles"], doc["row_m"] = p.Trestles, fixed(p.Row, 1)
		case species.Mussel:
			doc["rope_m"] = fixed(p.Rope, 1)
		default:
			doc["ground_m2"] = fixed(p.Ground, 1)
		}
		return emit(c.out, doc, listOf(findings...))
	}
	t := table{columns: []string{"figure", "value"}}
	t.add("batch", fmt.Sprintf("%s at %s, %s", num(float64(p.Count), 0), u.ShellLength(p.Length/1000), u.Write(p.Kg, units.Mass, 0)))
	switch s.Group {
	case species.Oyster:
		t.add("mesh", u.ShellLength(p.Mesh.Mm/1000))
		t.add("a bag", fmt.Sprintf("%d oysters, %s", p.PerBag, u.Write(p.BagKg, units.Mass, 1)))
		t.add("bags", num(float64(p.Bags), 0))
		t.add("trestles", fmt.Sprintf("%d, in %s of row", p.Trestles, u.Write(p.Row, units.Length, 0)))
		t.add("foreshore", u.Write(stocking.Ground(p.Row), units.Area, 0))
		if next := stocking.Outgrows(p.Mesh); !math.IsNaN(next) {
			t.say("Grade them up into the next mesh at %s.", u.ShellLength(next/1000))
		}
	case species.Mussel:
		t.add("rope socked", u.Write(p.Rope, units.Length, 0))
	default:
		t.add("ground sown", u.Write(p.Ground, units.Area, 0))
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
