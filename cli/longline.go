package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/cultchworks/longline"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("longline", command{
		about: "size the buoys a longline needs to hold its crop at harvest, or check the buoys it has",
		usage: "cultchworks longline --length L --spacing L --dropper L --crop MASS/LENGTH --buoy VOLUME\n" +
			"       [--species S] [--buoys N] [--format F] [--units U]",
		example: "cultchworks longline --length 100m --spacing 0.5m --dropper 6m --crop 12kg/m --buoy 200L",
		run:     longlineCommand,
	})
}

// perLength reads a mass on a length of rope, such as 12kg/m or 8lb/ft, in kg a metre.
func perLength(flag, text string) (float64, error) {
	top, under, ok := strings.Cut(text, "/")
	if !ok {
		return 0, usagef("--%s: %q is not a weight on a length of rope, such as 12kg/m", flag, text)
	}
	kg, err := units.Parse(top, units.Mass)
	if err != nil {
		return 0, usagef("--%s: %v", flag, err)
	}
	m, err := units.Parse("1 "+strings.TrimSpace(under), units.Length)
	if err != nil {
		return 0, usagef("--%s: %v", flag, err)
	}
	if !(kg > 0) {
		return 0, usagef("--%s must be above zero", flag)
	}
	return kg / m, nil
}

func longlineCommand(c *call) error {
	fs := c.options()
	speciesName := fs.String("species", "mussel", "the crop on the droppers")
	lengthText := fs.String("length", "", "the headline between its anchors, such as 100m")
	spacingText := fs.String("spacing", "", "the space between droppers, such as 0.5m")
	dropperText := fs.String("dropper", "", "the length of a dropper, such as 6m")
	cropText := fs.String("crop", "", "the crop on a length of dropper at harvest, such as 12kg/m")
	buoyText := fs.String("buoy", "", "the volume of a buoy, such as 200L")
	have := fs.Int("buoys", 0, "the buoys on the line, to check")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	s, err := species.Find(*speciesName)
	if err != nil {
		return usagef("--species: %v", err)
	}
	l := longline.Line{Group: s.Group}
	if l.Length, err = quantity("length", *lengthText, units.Length); err != nil {
		return err
	}
	if l.Spacing, err = quantity("spacing", *spacingText, units.Length); err != nil {
		return err
	}
	if l.Dropper, err = quantity("dropper", *dropperText, units.Length); err != nil {
		return err
	}
	if *cropText == "" {
		return usagef("give --crop")
	}
	if l.Crop, err = perLength("crop", *cropText); err != nil {
		return err
	}
	var m3 float64
	if m3, err = quantity("buoy", *buoyText, units.Volume); err != nil {
		return err
	}
	l.Buoy = m3 * 1000
	switch {
	case l.Length > 2000:
		return usagef("--length: a headline runs at most 2000 m")
	case l.Spacing > l.Length:
		return usagef("--spacing: the droppers are further apart than the line is long")
	case l.Dropper > 30:
		return usagef("--dropper: a dropper hangs at most 30 m")
	case l.Crop > 100:
		return usagef("--crop: at most 100 kg a metre")
	case l.Buoy < 5 || l.Buoy > 2000:
		return usagef("--buoy: give a buoy from 5 to 2000 litres")
	case *have < 0:
		return usagef("--buoys: give the buoys on the line")
	}
	need := l.Buoys()
	var findings []string
	if *have > 0 {
		switch spare := l.Spare(*have); {
		case spare < 0:
			findings = append(findings, fmt.Sprintf("%s cannot hold the crop up: the line sinks; it needs %d",
				count(*have, "buoy"), need))
		case spare < longline.Reserve:
			findings = append(findings, fmt.Sprintf("%s leave %s of their lift spare, under the %s kept for swell "+
				"and fouling; it needs %d", count(*have, "buoy"), pct(spare, 0), pct(longline.Reserve, 0), need))
		}
	}
	u := f.units
	spacing := l.Length / float64(need)
	if f.json() {
		doc := map[string]any{"droppers": l.Droppers(), "harvest_kg": fixed(l.Harvest(), 1), "load_kg": fixed(l.Load(), 1),
			"lift_kg": fixed(longline.Lift(l.Buoy), 2), "buoys": need, "buoy_spacing_m": fixed(spacing, 2),
			"findings": listOf(findings...)}
		if *have > 0 {
			doc["spare"] = fixed(l.Spare(*have), 4)
		}
		return emit(c.out, doc, findings)
	}
	t := table{columns: []string{"figure", "value"}}
	t.add("droppers", fmt.Sprintf("%d of %s", l.Droppers(), u.Depth(l.Dropper)))
	t.add("crop at harvest", u.Tonnage(l.Harvest(), 2))
	t.add("its weight in the water", u.Write(l.Load(), units.Mass, 0))
	t.add("a buoy lifts", u.Write(longline.Lift(l.Buoy), units.Mass, 1))
	t.add("buoys needed", fmt.Sprintf("%d, one every %s", need, u.Depth(spacing)))
	if *have > 0 {
		t.add("lift spare with "+count(*have, "buoy"), pct(l.Spare(*have), 0))
	}
	t.say("A %s line of %s keeps %s of the buoys' lift back for swell and fouling.", u.Write(l.Length, units.Length, 0),
		s.Name,
		pct(longline.Reserve, 0))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
