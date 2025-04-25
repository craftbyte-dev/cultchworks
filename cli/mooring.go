package cli

import (
	"fmt"

	"github.com/craftbyte-dev/cultchworks/mooring"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("mooring", command{
		about: "work out the pull a tidal current puts on a longline's droppers and the anchors that hold it",
		usage: "cultchworks mooring --droppers N --dropper L --diameter L --current SPEED [--along]\n" +
			"       [--anchor block|embedment] [--have MASS] [--format F] [--units U]",
		example: "cultchworks mooring --droppers 201 --dropper 6m --diameter 0.2m --current 1kn",
		run:     mooringCommand,
	})
}

func mooringCommand(c *call) error {
	fs := c.options()
	droppers := fs.Int("droppers", 0, "the droppers on the line")
	lengthText := fs.String("dropper", "", "the length of a dropper, such as 6m")
	diameterText := fs.String("diameter", "", "the crop's width on a dropper at harvest, such as 0.2m")
	currentText := fs.String("current", "", "the strongest tidal current, such as 1kn or 0.5m/s")
	along := fs.Bool("along", false, "the current runs along the line, so each dropper shelters the next")
	anchorKey := fs.String("anchor", "block", "the kind of anchor: block or embedment")
	haveText := fs.String("have", "", "the weight of the anchor at each end, to check")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *droppers < 1 || *droppers > 10000 {
		return usagef("--droppers: give the droppers on the line, 1 to 10000")
	}
	l := mooring.Line{Droppers: *droppers, Along: *along}
	var err error
	if l.Length, err = quantity("dropper", *lengthText, units.Length); err != nil {
		return err
	}
	if l.Diameter, err = quantity("diameter", *diameterText, units.Length); err != nil {
		return err
	}
	if l.Speed, err = quantity("current", *currentText, units.Speed); err != nil {
		return err
	}
	switch {
	case l.Length > 30:
		return usagef("--dropper: a dropper hangs at most 30 m")
	case l.Diameter > 1:
		return usagef("--diameter: a crop on a rope is at most 1 m across")
	case l.Speed > 5:
		return usagef("--current: at most 5 m/s, near 10 knots")
	}
	a, ok := mooring.FindAnchor(*anchorKey)
	if !ok {
		return usagef("--anchor: %q is not block or embedment", *anchorKey)
	}
	force := l.Force()
	need := a.Mass(force)
	var findings []string
	have := 0.0
	if *haveText != "" {
		if have, err = quantity("have", *haveText, units.Mass); err != nil {
			return err
		}
		if held := a.Holding(have); held < force/2*mooring.Safety {
			findings = append(findings, fmt.Sprintf("a %s %s at each end holds %s against %s of pull, %s with the "+
				"margin; it needs %s", f.units.Write(have, units.Mass, 0), a.Name, kilonewtons(held),
				kilonewtons(force/2), kilonewtons(force/2*mooring.Safety), f.units.Write(need, units.Mass, 0)))
		}
	}
	u := f.units
	if f.json() {
		doc := map[string]any{"force_kn": fixed(force/1000, 3), "per_end_kn": fixed(force/2000, 3), "anchor": a.Key,
			"anchor_kg": fixed(need, 0), "findings": listOf(findings...)}
		if have > 0 {
			doc["holds_kn"] = fixed(a.Holding(have)/1000, 3)
		}
		return emit(c.out, doc, findings)
	}
	way := "across the line"
	if *along {
		way = "along the line"
	}
	t := table{columns: []string{"figure", "value"}}
	t.add("pull on one dropper", kilonewtons(mooring.Drag(mooring.Cd, l.Length*l.Diameter, l.Speed)))
	t.add("pull on the line", kilonewtons(force))
	t.add("at each end", kilonewtons(force/2))
	t.add(a.Name+" each end", u.Write(need, units.Mass, 0))
	if have > 0 {
		t.add("the anchor given holds", kilonewtons(a.Holding(have)))
	}
	t.say("%s of current %s; anchors sized at %s times their share of the pull.", u.Write(l.Speed, units.Speed, 2), way,
		num(mooring.Safety, 0))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

// kilonewtons writes a force in kN.
func kilonewtons(n float64) string { return num(n/1000, 2) + " kN" }
