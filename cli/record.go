package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("record", command{
		about: "add to a farm record: place a lot, or grade, move, harvest it, or count its losses",
		usage: "cultchworks record place RECORD.json --lot ID --species S --area A --on DATE --count N --size L\n" +
			"       cultchworks record grade RECORD.json --lot ID --on DATE --count N --size L\n" +
			"       cultchworks record move RECORD.json --lot ID --on DATE --to AREA\n" +
			"       cultchworks record loss RECORD.json --lot ID --on DATE --count N\n" +
			"       cultchworks record harvest RECORD.json --lot ID --on DATE --count N --weight MASS\n" +
			"       [--dry-run]",
		example: "cultchworks record grade examples/saltings.json --lot B24-07 --on 2025-03-11 --count 110000 --size 44mm --dry-run",
		run:     recordCommand,
	})
}

func recordCommand(c *call) error {
	fs := c.options()
	id := fs.String("lot", "", "the lot")
	speciesName := fs.String("species", "", "the species, for a new lot")
	area := fs.String("area", "", "the area a new lot goes down in")
	to := fs.String("to", "", "the area a lot moves to")
	onText := fs.String("on", "", "the day it happened")
	n := fs.Int("count", 0, "the animals: placed, kept at grading, lost or harvested")
	sizeText := fs.String("size", "", "the shell length, such as 44mm")
	weightText := fs.String("weight", "", "the weight harvested, such as 1650kg")
	dry := fs.Bool("dry-run", false, "write the changed record out here instead of over the file")
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if len(words) != 2 {
		return usagef("give what to record, place, grade, move, loss or harvest, and one farm record")
	}
	verb, path := words[0], words[1]
	if *id == "" || *onText == "" {
		return usagef("give the --lot and the day it happened --on")
	}
	on, err := date("on", *onText)
	if err != nil {
		return err
	}
	size := func() (float64, error) {
		m, err := quantity("size", *sizeText, units.Length)
		return m * 1000, err
	}
	var change func(*farm.Farm) error
	switch verb {
	case "place":
		if *speciesName == "" || *area == "" {
			return usagef("a new lot needs --species and --area")
		}
		mm, err := size()
		if err != nil {
			return err
		}
		l := farm.Lot{ID: *id, Species: strings.ToLower(*speciesName), Area: *area, Placed: on.Format(dateLayout),
			Count: *n, Size: mm}
		change = func(f *farm.Farm) error { return f.Place(l) }
	case farm.Grade:
		mm, err := size()
		if err != nil {
			return err
		}
		e := farm.Event{On: on.Format(dateLayout), Kind: farm.Grade, Count: *n, Size: mm}
		change = func(f *farm.Farm) error { return f.Add(*id, e) }
	case farm.Move:
		if *to == "" {
			return usagef("give the area the lot moves --to")
		}
		e := farm.Event{On: on.Format(dateLayout), Kind: farm.Move, Area: *to}
		change = func(f *farm.Farm) error { return f.Add(*id, e) }
	case farm.Loss:
		e := farm.Event{On: on.Format(dateLayout), Kind: farm.Loss, Count: *n}
		change = func(f *farm.Farm) error { return f.Add(*id, e) }
	case farm.Harvest:
		kg, err := quantity("weight", *weightText, units.Mass)
		if err != nil {
			return err
		}
		e := farm.Event{On: on.Format(dateLayout), Kind: farm.Harvest, Count: *n, Kg: fixed(kg, 1)}
		change = func(f *farm.Farm) error { return f.Add(*id, e) }
	default:
		return usagef("%q is not place, grade, move, loss or harvest", verb)
	}
	rec, err := readFarm(path)
	if err != nil {
		return err
	}
	next, problems, err := rec.Change(change)
	switch {
	case errors.Is(err, farm.ErrNotClean):
		return fmt.Errorf("%s: %w", path, err)
	case err != nil:
		return usagef("%v", err)
	case len(problems) > 0:
		var lines []string
		for _, p := range problems {
			lines = append(lines, "  "+p.String())
		}
		return fmt.Errorf("%s: not recorded, as it would leave:\n%s", path, strings.Join(lines, "\n"))
	}
	if *dry {
		data, err := next.Marshal()
		if err != nil {
			return err
		}
		_, err = c.out.Write(data)
		return err
	}
	if err := next.Save(path); err != nil {
		return err
	}
	l, _ := next.Lot(*id)
	s := l.On(on)
	fmt.Fprintf(c.out, "Recorded: %s %s on %s; %s alive in %s.\n", verb, *id, on.Format(dateLayout),
		num(float64(s.Alive), 0), s.Area)
	return nil
}
