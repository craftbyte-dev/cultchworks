package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/cultchworks/relaying"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("relay", command{
		about: "plan relaying a lot from a class B or C area to cleaner water: whether it may, whether it fits, when it may come out",
		usage: "cultchworks relay RECORD.json --lot ID --to AREA --on DATE [--log LOG.csv | --water T1,...,T12]\n" +
			"       [--format F] [--units U]",
		example: "cultchworks relay examples/saltings.json --lot O24-05 --to \"Bay 3\" --on 2025-02-03 --log examples/bay3-temps.csv",
		run:     relayCommand,
	})
}

func relayCommand(c *call) error {
	fs := c.options()
	lotID := fs.String("lot", "", "the lot to relay")
	toName := fs.String("to", "", "the area it is relaid in")
	onText := fs.String("on", "", "the day it goes in")
	logPath := fs.String("log", "", "a sea temperature log for the clean area, for the days too cold to count")
	waterText := fs.String("water", "", "twelve monthly sea temperatures, January first, for the days too cold to count")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 || *lotID == "" || *toName == "" || *onText == "" {
		return usagef("give one farm record, the --lot, the area it goes --to and the day it goes in --on")
	}
	on, err := date("on", *onText)
	if err != nil {
		return err
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	l, ok := rec.Lot(*lotID)
	if !ok {
		return usagef("--lot: %s has no lot %q", words[0], *lotID)
	}
	if l.PlacedOn().After(on) {
		return usagef("--on: %s goes down on %s", l.ID, l.Placed)
	}
	to, ok := rec.Area(*toName)
	if !ok {
		return usagef("--to: %s has no area %q", words[0], *toName)
	}
	state := l.On(on)
	if state.Alive < 1 {
		return usagef("--lot: %s has nothing alive on %s", l.ID, on.Format(dateLayout))
	}
	from, _ := rec.Area(state.Area)
	if err := relaying.Allowed(from.Class, to.Class); err != nil {
		return usagef("%s is in %s: %v", l.ID, from.Name, err)
	}
	sp, err := species.Find(l.Species)
	if err != nil {
		return err
	}
	feeds := func(time.Time) bool { return true }
	source := "every day counted, with no water given"
	if *logPath != "" || *waterText != "" {
		w, src, err := waterFor(*waterText, *logPath)
		if err != nil {
			return err
		}
		feeds = func(d time.Time) bool { return w(d) >= sp.Depurate }
		source = "days under " + f.units.Write(sp.Depurate, units.Temperature, 0) + " left out, in " + src
	}
	plan, err := relaying.For(on, feeds)
	if err != nil {
		return usagef("%v: %s stops feeding under %s", err, sp.Name, f.units.Write(sp.Depurate, units.Temperature, 0))
	}
	var findings []string
	need, bagged := bagsFor(l, state)
	free := 0
	if bagged && to.Bags() > 0 {
		used := 0
		for _, other := range rec.Lots {
			s := other.On(on)
			if other.ID == l.ID || s.Area != to.Name || other.PlacedOn().After(on) {
				continue
			}
			if n, ok := bagsFor(other, s); ok {
				used += n
			}
		}
		free = to.Bags() - used
		if need > free {
			findings = append(findings, fmt.Sprintf("%s needs %d bags and %s has %d free of its %d", l.ID, need, to.Name, max(free, 0), to.Bags()))
		}
	}
	if f.json() {
		doc := map[string]any{"lot": l.ID, "from": from.Name, "from_class": from.Class, "to": to.Name, "to_class": to.Class,
			"in": plan.In.Format(dateLayout), "out": plan.Out.Format(dateLayout), "days": plan.Days, "cold_days": plan.Cold,
			"alive": state.Alive, "findings": listOf(findings...)}
		if bagged {
			doc["bags"] = need
		}
		return emit(c.out, doc, findings)
	}
	t := table{columns: []string{"lot", "alive", "from", "to", "bags", "in", "out from"}}
	bags := "not bagged"
	if bagged {
		bags = fmt.Sprintf("%d, %d free", need, max(free, 0))
	}
	t.add(l.ID, num(float64(state.Alive), 0), fmt.Sprintf("%s, class %s", from.Name, from.Class),
		fmt.Sprintf("%s, class %s", to.Name, to.Class), bags, plan.In.Format(dateLayout), plan.Out.Format(dateLayout))
	t.say("Relaid %s: %s of feeding, %s.", count(relaying.Months, "month"), count(plan.Days, "day"), source)
	if plan.Cold > 0 {
		t.say("%s too cold to count put the end back to %s.", capital(count(plan.Cold, "day")), plan.Out.Format(dateLayout))
	}
	t.say("Record the move with: cultchworks record move %s --lot %s --to %q --on %s", words[0], l.ID, to.Name,
		plan.In.Format(dateLayout))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
