package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/growth"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("grow", command{
		about: "grow a seed size month by month through a year of sea temperatures, and say when it reaches market",
		usage: "cultchworks grow --species S --seed SIZE --start DATE --water T1,...,T12 [--months N] [--to SIZE]\n" +
			"       [--format F] [--units U]",
		example: "cultchworks grow --species pacific --seed 12mm --start 2025-04-01 --water 8,8,9,11,14,17,19,19,17,14,11,9",
		run:     grow,
	})
}

const dateLayout = "2006-01-02"

// date reads a day written like 2025-04-01.
func date(flag, text string) (time.Time, error) {
	t, err := time.Parse(dateLayout, strings.TrimSpace(text))
	if err != nil {
		return time.Time{}, usagef("--%s: %q is not a day like 2025-04-01", flag, text)
	}
	return t, nil
}

// waterYear reads twelve monthly sea temperatures, January first, in C or with a unit.
func waterYear(text string) (growth.Year, error) {
	var y growth.Year
	parts := strings.Split(text, ",")
	if len(parts) != 12 {
		return y, usagef("--water: give twelve monthly temperatures, January first, not %d", len(parts))
	}
	for i, p := range parts {
		p = strings.TrimSpace(p)
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			if v, err = units.Parse(p, units.Temperature); err != nil {
				return y, usagef("--water month %d: %q is not a temperature", i+1, p)
			}
		}
		y[i] = v
	}
	if err := y.Check(); err != nil {
		return y, usagef("--water: %v", err)
	}
	return y, nil
}

// shellSize reads a size given as a shell length or as a whole weight, and gives the
// length in mm.
func shellSize(flag, text string, s species.Species) (float64, error) {
	if m, err := units.Parse(text, units.Length); err == nil {
		if !(m > 0) {
			return 0, usagef("--%s must be above zero", flag)
		}
		return m * 1000, nil
	}
	kg, err := units.Parse(text, units.Mass)
	if err != nil || !(kg > 0) {
		return 0, usagef("--%s: %q is neither a shell length nor a weight", flag, text)
	}
	return s.Length(kg * 1000), nil
}

func grow(c *call) error {
	fs := c.options()
	name := fs.String("species", "", "the shellfish grown")
	seedText := fs.String("seed", "", "the size it starts at, a shell length or a whole weight")
	startText := fs.String("start", "", "the day it goes out")
	waterText := fs.String("water", "", "the sea's mean temperature each month, January first")
	months := fs.Int("months", 24, "the months to grow it for")
	toText := fs.String("to", "", "the size to grow it to; the species' market size if not given")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *name == "" || *seedText == "" || *startText == "" || *waterText == "" {
		return usagef("give the --species, the --seed, the --start and the --water")
	}
	s, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	seed, err := shellSize("seed", *seedText, s)
	if err != nil {
		return err
	}
	start, err := date("start", *startText)
	if err != nil {
		return err
	}
	y, err := waterYear(*waterText)
	if err != nil {
		return err
	}
	if *months < 1 || *months > 120 {
		return usagef("--months: grow for 1 to 120 months")
	}
	target := s.Market
	if *toText != "" {
		if target, err = shellSize("to", *toText, s); err != nil {
			return err
		}
	}
	end := start.AddDate(0, *months, 0)
	points, err := growth.Grow(s, seed, start, y, int(end.Sub(start).Hours()/24))
	if err != nil {
		return usagef("%v", err)
	}
	u := f.units
	at, reachErr := growth.Reaches(points, target)
	var finding string
	if errors.Is(reachErr, growth.ErrNever) {
		finding = fmt.Sprintf("it does not reach %s in %s", u.ShellLength(target/1000), count(*months, "month"))
	}
	if f.json() {
		var rows []map[string]any
		for _, p := range monthly(points) {
			rows = append(rows, map[string]any{"day": p.Day.Format(dateLayout), "length_mm": fixed(p.Length, 1),
				"weight_g": fixed(p.Weight, 1), "water_c": fixed(p.Water, 1)})
		}
		doc := map[string]any{"species": s.Key, "seed_mm": fixed(seed, 1), "target_mm": fixed(target, 1), "months": rows,
			"findings": listOf(finding)}
		if reachErr == nil {
			doc["reaches"] = at.Day.Format(dateLayout)
		}
		return emit(c.out, doc, listOf(finding))
	}
	t := table{columns: []string{"month", "water", "length", "weight", "grade"}}
	for _, p := range monthly(points) {
		grade := ""
		if g, ok := s.GradeOf(p.Weight); ok {
			grade = g.Name
		}
		t.add(p.Day.Format("2006-01"), u.Write(p.Water, units.Temperature, 1), u.ShellLength(p.Length/1000),
			u.Each(p.Weight/1000), grade)
	}
	t.say("%s from %s, put out on %s.", capital(s.Name), u.ShellLength(seed/1000), start.Format(dateLayout))
	if reachErr == nil {
		t.say("It reaches %s on %s, after %s.", u.ShellLength(target/1000), at.Day.Format(dateLayout),
			count(int(at.Day.Sub(start).Hours()/24), "day"))
	} else {
		t.check("%s", finding)
	}
	return f.show(c.out, t)
}

// monthly keeps the first point of each month and the last point grown.
func monthly(points []growth.Point) []growth.Point {
	var out []growth.Point
	for i, p := range points {
		if i == 0 || p.Day.Day() == 1 || i == len(points)-1 {
			out = append(out, p)
		}
	}
	return out
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// listOf is the non-empty strings given, never nil, so JSON writes a list.
func listOf(s ...string) []string {
	out := []string{}
	for _, x := range s {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}
