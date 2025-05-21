package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/cultchworks/bloom"
	"github.com/craftbyte-dev/cultchworks/classify"
	"github.com/craftbyte-dev/cultchworks/depuration"
	"github.com/craftbyte-dev/cultchworks/oxygen"
	"github.com/craftbyte-dev/cultchworks/shelf"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/toxins"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("explain", command{
		about:   "give the limits and rules a check is made against, from the tables the checks use",
		usage:   "cultchworks explain [TOPIC] [--format F] [--units U]",
		example: "cultchworks explain classes",
		run:     explainCommand,
	})
}

// topic is a set of rules explain can give: a table of its figures and the lines under it.
type topic struct {
	about string
	build func(u units.System) table
}

var topics = map[string]topic{
	"classes":   {"the E. coli limits a harvesting area is classed by", classesTopic},
	"toxins":    {"the biotoxin limits that close an area, and how it opens again", toxinsTopic},
	"bloom":     {"the counts of harmful algae that call for toxin tests", bloomTopic},
	"purifying": {"what a depuration tank must hold to, by species", purifyingTopic},
	"keeping":   {"how long live shellfish keep out of the water, by species", keepingTopic},
	"oxygen":    {"the oxygen live shellfish take, by group", oxygenTopic},
}

// Topics lists the topics explain gives, for the tests.
func Topics() []string {
	names := make([]string, 0, len(topics))
	for n := range topics {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func explainCommand(c *call) error {
	fs := c.options()
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) > 1 {
		return usagef("give one topic, not %d", len(words))
	}
	if len(words) == 0 {
		t := table{columns: []string{"topic", "what it gives"}}
		for _, n := range Topics() {
			t.add(n, topics[n].about)
		}
		if f.json() {
			doc := map[string]string{}
			for _, r := range t.rows {
				doc[r[0]] = r[1]
			}
			return emit(c.out, doc, nil)
		}
		return f.show(c.out, t)
	}
	name := strings.ToLower(strings.TrimSpace(words[0]))
	tp, ok := topics[name]
	if !ok {
		return usagef("no topic %q: %s", words[0], strings.Join(Topics(), ", "))
	}
	t := tp.build(f.units)
	if f.json() {
		rows := make([]map[string]string, len(t.rows))
		for i, r := range t.rows {
			rows[i] = map[string]string{}
			for j, col := range t.columns {
				rows[i][col] = r[j]
			}
		}
		return emit(c.out, map[string]any{"topic": name, "about": tp.about, "rows": rows, "rules": t.lines}, nil)
	}
	return f.show(c.out, t)
}

func classesTopic(units.System) table {
	t := table{columns: []string{"class", "results at or under", "share", "none over", "before sale"}}
	for _, c := range classify.Classes {
		t.add(c.Name, num(c.Limit, 0), pct(c.Share, 0), num(c.Ceiling, 0), c.Treatment)
	}
	t.say("Results are E. coli, MPN in 100 g of flesh and liquor.")
	t.say("An area meeting no class is %s: %s.", classify.Prohibited.Name, classify.Prohibited.Treatment)
	return t
}

func toxinsTopic(units.System) table {
	t := table{columns: []string{"group", "toxin", "limit"}}
	for _, x := range toxins.Toxins {
		t.add(x.Name, x.About, num(x.Limit, 0)+" "+x.Unit)
	}
	t.say("One result over a group's limit closes the area to harvest.")
	t.say("It opens again for that group on the second clear result in a row.")
	return t
}

func bloomTopic(units.System) table {
	t := table{columns: []string{"genus", "makes", "trigger"}}
	for _, g := range bloom.Genera {
		t.add(g.Name, g.Toxin, num(g.Trigger, 0)+" cells/l")
	}
	t.say("A count at or over its trigger calls for flesh tests for the toxin the genus makes.")
	return t
}

// perArea writes a weight on a square metre in the system's units.
func perArea(u units.System, kg float64) string {
	one, err := units.To(1, units.Area, u.Unit(units.Area))
	if err != nil {
		panic(err)
	}
	return u.Write(kg/one, units.Mass, 0) + "/" + u.Unit(units.Area)
}

// perKg writes litres a kg in the system's units.
func perKg(u units.System, litres float64) string {
	vol, err := units.To(litres/1000, units.Volume, u.Unit(units.Volume))
	if err != nil {
		panic(err)
	}
	kg, err := units.To(1, units.Mass, u.Unit(units.Mass))
	if err != nil {
		panic(err)
	}
	return num(vol/kg, 1) + " " + u.Unit(units.Volume) + "/" + u.Unit(units.Mass)
}

func purifyingTopic(u units.System) table {
	t := table{columns: []string{"species", "water at least", "salinity at least", "tray load at most"}}
	for _, s := range species.All() {
		t.add(s.Name, u.Write(s.Depurate, units.Temperature, 0), num(s.DepurateSalinity, 1),
			perArea(u, depuration.Load[s.Group]))
	}
	t.say("A cycle runs at least %d hours, in water no warmer than %s.", depuration.Hours,
		u.Write(depuration.Warmest, units.Temperature, 0))
	t.say("The tank holds at least %s of water and passes it all under the UV lamps %s an hour.",
		perKg(u, depuration.WaterPerKg), times(depuration.Turnover))
	t.say("A reading out of bounds starts the cycle again; a gap in the log does not count to it.")
	return t
}

// times writes how many times, as once, twice or a number.
func times(n float64) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	}
	return num(n, 1) + " times"
}

func keepingTopic(u units.System) table {
	cold, warm := u.Write(shelf.Coldest, units.Temperature, 0), u.Write(shelf.Warmest, units.Temperature, 0)
	t := table{columns: []string{"species", "days at " + u.Write(shelf.Reference, units.Temperature, 0),
		"days at " + cold, "days at " + warm}}
	for _, s := range species.All() {
		t.add(s.Name, num(shelf.Days(s, shelf.Reference), 1), num(shelf.Days(s, shelf.Coldest), 1),
			num(shelf.Days(s, shelf.Warmest), 1))
	}
	t.say("The life is used %s times faster for each %s warmer.", num(shelf.Q10, 1), u.Degrees(10, 0))
	t.say("Keep them between %s and %s: colder they take chill, warmer Vibrio grows.", cold, warm)
	return t
}

func oxygenTopic(u units.System) table {
	t := table{columns: []string{"group", "at " + u.Write(10, units.Temperature, 0), "at " + u.Write(15, units.Temperature, 0),
		"at " + u.Write(20, units.Temperature, 0)}}
	perMass, err := units.To(1, units.Mass, u.Unit(units.Mass))
	if err != nil {
		panic(err)
	}
	for _, g := range []species.Group{species.Oyster, species.Mussel, species.Clam} {
		row := []string{string(g)}
		for _, temp := range []float64{10, 15, 20} {
			row = append(row, fmt.Sprintf("%s mg/%s/h", num(oxygen.Demand(g, 1, temp)/perMass, 1), u.Unit(units.Mass)))
		}
		t.add(row...)
	}
	t.say("They take %s times as much for each %s warmer.", num(oxygen.Q10, 1), u.Degrees(10, 0))
	return t
}
