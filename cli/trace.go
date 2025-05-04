package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/cultchworks/classify"
	"github.com/craftbyte-dev/cultchworks/closure"
	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/toxins"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("trace", command{
		about: "write the movement document for a harvest, checked against toxins and rain, or list harvests from an area for a recall",
		usage: "cultchworks trace RECORD.json --lot ID --on DATE [--toxins RESULTS.csv] [--rain RAIN.csv [--trigger MM]]\n" +
			"       cultchworks trace RECORD.json --area A [--from DATE] [--to DATE]\n" +
			"       [--format F] [--units U]",
		example: "cultchworks trace examples/saltings.json --lot M24-03 --on 2025-01-13 --toxins examples/toxin-results.csv",
		run:     traceCommand,
	})
}

// treatment is what a class of area needs before its shellfish are sold.
func treatment(class string) string {
	for _, c := range classify.Classes {
		if c.Name == class {
			return c.Treatment
		}
	}
	return classify.Prohibited.Treatment
}

func traceCommand(c *call) error {
	fs := c.options()
	id := fs.String("lot", "", "the lot harvested")
	onText := fs.String("on", "", "the day of the harvest")
	toxinsPath := fs.String("toxins", "", "the biotoxin results, to check the area was open")
	rainPath := fs.String("rain", "", "the rain log, to check no rain closure was in force")
	trigger := fs.Float64("trigger", 20, "the rain in 24 h, mm, that closes the area for 48 h")
	area := fs.String("area", "", "the area to list every harvest from, for a recall")
	fromText := fs.String("from", "", "the first day of the recall")
	toText := fs.String("to", "", "the last day of the recall")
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
	if (*id == "") == (*area == "") {
		return usagef("give --lot and --on for a document, or --area for a recall, one of them")
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	if *area != "" {
		return recall(c, f, rec, *area, *fromText, *toText)
	}
	if *onText == "" {
		return usagef("give the day of the harvest --on")
	}
	on, err := date("on", *onText)
	if err != nil {
		return err
	}
	var taken *farm.Taken
	for _, h := range rec.Harvests(on, on) {
		if h.Lot.ID == *id {
			taken = &h
			break
		}
	}
	if taken == nil {
		return fmt.Errorf("%s: lot %s has no harvest on %s", words[0], *id, on.Format(dateLayout))
	}
	a, _ := rec.Area(taken.Area)
	var findings []string
	if a.Class == "C" || a.Class == classify.Prohibited.Name {
		findings = append(findings, fmt.Sprintf("%s is class %s: %s", a.Name, a.Class, treatment(a.Class)))
	}
	if *toxinsPath != "" {
		all, err := readToxins(*toxinsPath)
		if err != nil {
			return err
		}
		var upto []toxins.Result
		for _, r := range all {
			if !r.Day.After(on) {
				upto = append(upto, r)
			}
		}
		for _, x := range toxins.Shut(toxins.Closures(upto, 7*24*time.Hour), on) {
			if x.Area == a.Name {
				findings = append(findings, fmt.Sprintf("%s was shut for %s from %s", a.Name, x.Toxin.Name,
					x.From.Format(dateLayout)))
			}
		}
	}
	if *rainPath != "" {
		log, err := readRain(*rainPath)
		if err != nil {
			return err
		}
		cs := closure.Closures(log, closure.Rule{Trigger: *trigger, Within: 24 * time.Hour, Close: 48 * time.Hour})
		for hr := 6; hr <= 18; hr++ {
			if cl, ok := closure.Closed(cs, on.Add(time.Duration(hr)*time.Hour)); ok {
				findings = append(findings, fmt.Sprintf("rain closed the area from %s to %s",
					cl.From.Format(closure.TimeLayout), cl.To.Format(closure.TimeLayout)))
				break
			}
		}
	}
	u := f.units
	e := taken.Event
	if f.json() {
		return emit(c.out, map[string]any{"farm": rec.Name, "lot": taken.Lot.ID, "species": taken.Lot.Species,
			"area": a.Name, "class": a.Class, "harvested": e.On, "count": e.Count, "kg": e.Kg, "size_mm": taken.Size,
			"treatment": treatment(a.Class), "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"movement document", ""}}
	t.add("from", rec.Name)
	t.add("harvesting area", fmt.Sprintf("%s, class %s", a.Name, a.Class))
	t.add("lot", fmt.Sprintf("%s, %s", taken.Lot.ID, taken.Lot.Species))
	t.add("harvested", e.On)
	t.add("quantity", fmt.Sprintf("%s, %s, at %s", num(float64(e.Count), 0), u.Write(e.Kg, units.Mass, 0),
		u.ShellLength(taken.Size/1000)))
	t.add("before sale", treatment(a.Class))
	if len(findings) > 0 {
		t.say("Do not send this batch until the checks below are cleared.")
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

func recall(c *call, f *form, rec farm.Farm, area, fromText, toText string) error {
	if _, ok := rec.Area(area); !ok {
		return usagef("--area: %q is not in the record", area)
	}
	var from, to time.Time
	var err error
	if fromText != "" {
		if from, err = date("from", fromText); err != nil {
			return err
		}
	}
	if toText != "" {
		if to, err = date("to", toText); err != nil {
			return err
		}
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return usagef("--to comes before --from")
	}
	var list []farm.Taken
	for _, h := range rec.Harvests(from, to) {
		if h.Area == area {
			list = append(list, h)
		}
	}
	u := f.units
	if f.json() {
		var rows []map[string]any
		for _, h := range list {
			rows = append(rows, map[string]any{"day": h.Event.On, "lot": h.Lot.ID, "species": h.Lot.Species,
				"count": h.Event.Count, "kg": h.Event.Kg})
		}
		return emit(c.out, map[string]any{"area": area, "harvests": rows}, nil)
	}
	t := table{columns: []string{"day", "lot", "species", "count", "weight"}}
	n, kg := 0, 0.0
	for _, h := range list {
		t.add(h.Event.On, h.Lot.ID, h.Lot.Species, num(float64(h.Event.Count), 0), u.Write(h.Event.Kg, units.Mass, 0))
		n += h.Event.Count
		kg += h.Event.Kg
	}
	t.say("%s from %s: %s, %s.", count(len(list), "harvest"), area, num(float64(n), 0), u.Tonnage(kg, 2))
	return f.show(c.out, t)
}
