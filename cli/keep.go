package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/shelf"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("keep", command{
		about: "how long live shellfish keep out of the water at a temperature, and when a batch must be used by",
		usage: "cultchworks keep --species S --temp T [--harvested \"DAY HH:MM\"] [--now \"DAY HH:MM\"] [--format F]\n" +
			"       [--units U]",
		example: "cultchworks keep --species pacific --temp 5C --harvested \"2025-03-10 06:00\"",
		run:     keepCommand,
	})
}

// stamp reads a time given as a day and an hour.
func stamp(flag, text string) (time.Time, error) {
	t, err := time.Parse("2006-01-02 15:04", strings.TrimSpace(text))
	if err != nil {
		return time.Time{}, usagef("--%s: %q is not a time like 2025-03-10 06:00", flag, text)
	}
	return t, nil
}

func keepCommand(c *call) error {
	fs := c.options()
	speciesName := fs.String("species", "", "the shellfish kept")
	tempText := fs.String("temp", "", "the temperature they are kept at, such as 5C")
	harvestedText := fs.String("harvested", "", "when they came out of the water")
	nowText := fs.String("now", "", "the time to give the life left at")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *speciesName == "" || *tempText == "" {
		return usagef("give --species and --temp")
	}
	s, err := species.Find(*speciesName)
	if err != nil {
		return usagef("--species: %v", err)
	}
	temp, err := units.Parse(*tempText, units.Temperature)
	if err != nil || temp < -5 || temp > 35 {
		return usagef("--temp: %q is not a storage temperature", *tempText)
	}
	var harvested, now time.Time
	if *harvestedText != "" {
		if harvested, err = stamp("harvested", *harvestedText); err != nil {
			return err
		}
	}
	if *nowText != "" {
		if harvested.IsZero() {
			return usagef("--now needs --harvested")
		}
		if now, err = stamp("now", *nowText); err != nil {
			return err
		}
		if now.Before(harvested) {
			return usagef("--now comes before --harvested")
		}
	}
	u := f.units
	days := shelf.Days(s, temp)
	var findings []string
	switch {
	case temp < shelf.Coldest:
		findings = append(findings, fmt.Sprintf("%s is under %s: the shells gape and the animals die of chill",
			u.Write(temp, units.Temperature, 1), u.Write(shelf.Coldest, units.Temperature, 0)))
	case temp > shelf.Warmest:
		findings = append(findings, fmt.Sprintf("%s is over %s: Vibrio grows in them; chill them",
			u.Write(temp, units.Temperature, 1), u.Write(shelf.Warmest, units.Temperature, 0)))
	}
	doc := map[string]any{"species": s.Key, "temp_c": temp, "days": fixed(days, 2)}
	var useBy string
	left := days
	if !harvested.IsZero() {
		useBy = harvested.Add(time.Duration(days * 24 * float64(time.Hour))).Format("2006-01-02 15:04")
		doc["use_by"] = useBy
		if !now.IsZero() {
			used := shelf.Used(s, []shelf.Reading{{At: harvested, Temp: temp}}, now)
			left = shelf.Left(s, used, temp)
			doc["used"], doc["days_left"] = fixed(used, 4), fixed(left, 2)
			if used >= 1 {
				findings = append(findings, fmt.Sprintf("the batch passed its use by of %s", useBy))
			}
		}
	}
	if f.json() {
		doc["findings"] = listOf(findings...)
		return emit(c.out, doc, findings)
	}
	t := table{columns: []string{"kept at", "days out of water"}}
	for c := 2.0; c <= 12; c += 2 {
		t.add(u.Write(c, units.Temperature, 0), num(shelf.Days(s, c), 1))
	}
	t.say("%s keeps %s out of the water at %s.", capital(s.Name), units.Hours(days*24), u.Write(temp, units.Temperature, 1))
	if useBy != "" {
		t.say("Out of the water %s: use by %s.", harvested.Format("2006-01-02 15:04"), useBy)
	}
	if !now.IsZero() {
		t.say("On %s, %s of their life is left.", now.Format("2006-01-02 15:04"), units.Hours(left*24))
	}
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
