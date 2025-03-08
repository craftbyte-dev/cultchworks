package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("convert", command{
		about:   "turn a quantity into another unit, or list the units a kind of quantity is read in",
		usage:   "cultchworks convert QUANTITY --to UNIT --kind KIND, or convert --kind KIND",
		example: "cultchworks convert 3 fathoms --to m --kind length",
		run:     convert,
	})
}

var kinds = map[string]units.Kind{"length": units.Length, "mass": units.Mass, "temperature": units.Temperature,
	"duration": units.Duration, "volume": units.Volume, "flow": units.Flow, "speed": units.Speed, "area": units.Area}

func convert(c *call) error {
	fs := c.options()
	kindText := fs.String("kind", "", "the kind of quantity: length, mass, temperature, duration, volume, flow, speed or area")
	to := fs.String("to", "", "the unit to write it in")
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	kind, ok := kinds[*kindText]
	if !ok {
		return usagef("--kind: give one of area, duration, flow, length, mass, speed, temperature, volume")
	}
	if len(words) == 0 {
		if *to != "" {
			return usagef("give the quantity to convert")
		}
		_, err := fmt.Fprintf(c.out, "%s is read in %s.\n", *kindText, strings.Join(units.Names(kind), ", "))
		return err
	}
	if *to == "" {
		return usagef("give the unit to convert --to")
	}
	v, err := units.Parse(strings.Join(words, " "), kind)
	if err != nil {
		return usagef("%v", err)
	}
	w, err := units.To(v, kind, *to)
	if err != nil {
		return usagef("--to: %v", err)
	}
	_, err = fmt.Fprintf(c.out, "%s is %s %s.\n", strings.Join(words, " "), units.Number(w, 4), *to)
	return err
}
