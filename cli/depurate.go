package cli

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/depuration"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("depurate", command{
		about: "check a batch set to purify against its tank: water, salinity, load, UV turnover, and when it comes out",
		usage: "cultchworks depurate --species S --load MASS --tank VOLUME --trays AREA --flow FLOW --temp T\n" +
			"       --salinity S [--start \"DAY HH:MM\"] [--hours N] [--format F] [--units U]",
		example: "cultchworks depurate --species pacific --load 600kg --tank 2400L --trays 12m2 --flow 45l/min " +
			"--temp 11C --salinity 31 --start \"2025-04-07 08:00\"",
		run: depurateCommand,
	})
}

// quantity reads an option written with its unit, and refuses one at or under zero.
func quantity(flag, text string, kind units.Kind) (float64, error) {
	if strings.TrimSpace(text) == "" {
		return 0, usagef("give --%s", flag)
	}
	v, err := units.Parse(text, kind)
	if err != nil {
		return 0, usagef("--%s: %v", flag, err)
	}
	if !(v > 0) {
		return 0, usagef("--%s must be above zero", flag)
	}
	return v, nil
}

func depurateCommand(c *call) error {
	fs := c.options()
	speciesName := fs.String("species", "", "the species in the batch")
	loadText := fs.String("load", "", "the weight of shellfish in the tank, such as 600kg")
	tankText := fs.String("tank", "", "the water the tank holds, such as 2400L")
	traysText := fs.String("trays", "", "the area of the tank's trays, such as 12m2")
	flowText := fs.String("flow", "", "the water passing the UV lamps, such as 45l/min")
	tempText := fs.String("temp", "", "the water temperature, such as 11C")
	salinity := fs.Float64("salinity", math.NaN(), "the water's practical salinity")
	startText := fs.String("start", "", "when the batch went in, such as \"2025-04-07 08:00\"")
	hours := fs.Float64("hours", depuration.Hours, "the cycle to run, hours")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *speciesName == "" {
		return usagef("give --species")
	}
	s, err := species.Find(*speciesName)
	if err != nil {
		return usagef("--species: %v", err)
	}
	b := depuration.Batch{Species: s, Hours: *hours}
	var t depuration.Tank
	if b.Kg, err = quantity("load", *loadText, units.Mass); err != nil {
		return err
	}
	var m3, lpm float64
	if m3, err = quantity("tank", *tankText, units.Volume); err != nil {
		return err
	}
	if t.TrayArea, err = quantity("trays", *traysText, units.Area); err != nil {
		return err
	}
	if lpm, err = quantity("flow", *flowText, units.Flow); err != nil {
		return err
	}
	t.Litres, t.Flow = m3*1000, lpm*60
	if strings.TrimSpace(*tempText) == "" {
		return usagef("give --temp")
	}
	if b.Temp, err = units.Parse(*tempText, units.Temperature); err != nil || b.Temp < -2 || b.Temp > 40 {
		return usagef("--temp: %q is not a water temperature", *tempText)
	}
	if !(*salinity >= 0 && *salinity <= 45) {
		return usagef("--salinity: give the practical salinity, 0 to 45")
	}
	b.Salinity = *salinity
	if !(*hours > 0 && *hours <= 24*14) {
		return usagef("--hours: give a cycle from above 0 to 336 hours")
	}
	if *startText != "" {
		if b.Start, err = time.Parse("2006-01-02 15:04", strings.TrimSpace(*startText)); err != nil {
			return usagef("--start: %q is not a time like 2025-04-07 08:00", *startText)
		}
	}
	checks := depuration.Checks(t, b)
	most := depuration.Most(t, s)
	u := f.units
	write := func(ch depuration.Check, v float64) string {
		switch ch.Name {
		case depuration.Temperature:
			return u.Write(v, units.Temperature, 1)
		case depuration.Salinity:
			return num(v, 1)
		case depuration.TrayLoad:
			return rate(u, v, units.Mass, units.Area)
		case depuration.Water:
			return rate(u, v/1000, units.Volume, units.Mass)
		case depuration.UV:
			return num(v, 2) + " an hour"
		}
		return num(v, 0) + " h"
	}
	var findings []string
	for _, ch := range checks {
		if !ch.OK() {
			findings = append(findings, fmt.Sprintf("the %s is %s; it needs %s", ch.Name, write(ch, ch.Have), need(ch, write)))
		}
	}
	if b.Kg > most+1e-9 {
		findings = append(findings, fmt.Sprintf("the tank takes at most %s of %s; split the batch",
			u.Write(most, units.Mass, 0), s.Name))
	}
	ready := ""
	if !b.Start.IsZero() {
		ready = b.Ready().Format("2006-01-02 15:04")
	}
	if f.json() {
		var list []map[string]any
		for _, ch := range checks {
			doc := map[string]any{"check": ch.Name, "have": fixed(ch.Have, 3), "least": ch.Least, "ok": ch.OK()}
			if !math.IsInf(ch.Most, 1) {
				doc["most"] = ch.Most
			}
			list = append(list, doc)
		}
		return emit(c.out, map[string]any{"species": s.Key, "checks": list, "most_kg": fixed(most, 1), "ready": ready,
			"findings": listOf(findings...)}, findings)
	}
	tab := table{columns: []string{"check", "have", "need", "ok"}}
	for _, ch := range checks {
		ok := "yes"
		if !ch.OK() {
			ok = "NO"
		}
		tab.add(ch.Name, write(ch, ch.Have), need(ch, write), ok)
	}
	tab.say("%s of %s in a tank that takes at most %s of them.", u.Write(b.Kg, units.Mass, 0), s.Name,
		u.Write(most, units.Mass, 0))
	if ready != "" {
		if len(findings) == 0 {
			tab.say("In at %s, out at %s.", b.Start.Format("2006-01-02 15:04"), ready)
		} else {
			tab.say("In at %s; it may not come out at %s until every check passes.", b.Start.Format("2006-01-02 15:04"),
				ready)
		}
	}
	for _, x := range findings {
		tab.check("%s", x)
	}
	return f.show(c.out, tab)
}

// rate writes a base quantity of one kind per base unit of another in the system's units,
// such as kg/m2 or lb/ft2.
func rate(u units.System, v float64, top, under units.Kind) string {
	a, _ := units.To(v, top, u.Unit(top))
	b, _ := units.To(1, under, u.Unit(under))
	return num(a/b, 1) + " " + u.Unit(top) + "/" + u.Unit(under)
}

// need writes the range a check must lie in.
func need(ch depuration.Check, write func(depuration.Check, float64) string) string {
	switch {
	case math.IsInf(ch.Most, 1):
		return "at least " + write(ch, ch.Least)
	case ch.Least == 0:
		return "at most " + write(ch, ch.Most)
	}
	return write(ch, ch.Least) + " to " + write(ch, ch.Most)
}
