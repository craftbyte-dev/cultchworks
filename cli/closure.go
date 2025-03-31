package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/closure"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("closure", command{
		about: "find when heavy rain closed an area under its management plan, and check the days a harvest was planned",
		usage: "cultchworks closure RAIN.csv [--trigger MM] [--within HOURS] [--close HOURS] [--harvest DATE,...]\n" +
			"       [--format F]",
		example: "cultchworks closure examples/creek-rain.csv --trigger 20 --within 24h --close 48h --harvest 2025-01-27,2025-02-03",
		run:     closureCommand,
	})
}

func readRain(path string) ([]closure.Rain, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	log, err := closure.Read(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return log, nil
}

func hoursOption(flag, text string) (time.Duration, error) {
	h, err := units.Parse(text, units.Duration)
	if err != nil || !(h > 0) || h > 24*90 {
		return 0, usagef("--%s: %q is not a time from above 0 to 90 days", flag, text)
	}
	return time.Duration(h * float64(time.Hour)).Round(time.Minute), nil
}

func closureCommand(c *call) error {
	fs := c.options()
	trigger := fs.Float64("trigger", 20, "the rain, mm, that closes the area")
	withinText := fs.String("within", "24h", "the run of hours the rain is summed over")
	closeText := fs.String("close", "48h", "how long the area stays closed after the rain")
	harvestText := fs.String("harvest", "", "days a harvest was planned, to check against the closures")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one rain log")
	}
	if !(*trigger > 0 && *trigger < 500) {
		return usagef("--trigger: give the rain in mm, above 0")
	}
	within, err := hoursOption("within", *withinText)
	if err != nil {
		return err
	}
	shut, err := hoursOption("close", *closeText)
	if err != nil {
		return err
	}
	var harvests []time.Time
	if *harvestText != "" {
		for _, d := range strings.Split(*harvestText, ",") {
			day, err := date("harvest", d)
			if err != nil {
				return err
			}
			harvests = append(harvests, day)
		}
	}
	log, err := readRain(words[0])
	if err != nil {
		return err
	}
	cs := closure.Closures(log, closure.Rule{Trigger: *trigger, Within: within, Close: shut})
	var findings []string
	for _, h := range harvests {
		// A harvest is out the whole working day, so any closed hour in it counts.
		for hr := 6; hr <= 18; hr++ {
			if cl, ok := closure.Closed(cs, h.Add(time.Duration(hr)*time.Hour)); ok {
				findings = append(findings, fmt.Sprintf("the harvest on %s falls in the closure from %s to %s",
					h.Format(dateLayout), cl.From.Format(closure.TimeLayout), cl.To.Format(closure.TimeLayout)))
				break
			}
		}
	}
	total, rain := 0.0, 0.0
	for _, x := range cs {
		total += x.Hours()
	}
	for _, r := range log {
		rain += r.Mm
	}
	if f.json() {
		var rows []map[string]any
		for _, x := range cs {
			rows = append(rows, map[string]any{"from": x.From.Format(closure.TimeLayout), "to": x.To.Format(closure.TimeLayout),
				"hours": fixed(x.Hours(), 1), "peak_mm": fixed(x.Peak, 1), "peak_at": x.PeakAt.Format(closure.TimeLayout)})
		}
		return emit(c.out, map[string]any{"closures": rows, "closed_hours": fixed(total, 1), "findings": listOf(findings...)},
			findings)
	}
	t := table{columns: []string{"closed from", "opens", "hours", "most rain"}}
	for _, x := range cs {
		t.add(x.From.Format(closure.TimeLayout), x.To.Format(closure.TimeLayout), num(x.Hours(), 0),
			fmt.Sprintf("%s mm to %s", num(x.Peak, 1), x.PeakAt.Format(closure.TimeLayout)))
	}
	end := log[len(log)-1].At.Add(time.Hour)
	span := end.Sub(log[0].At).Hours()
	t.say("%s mm fell in %s; the area was closed %s of the time under a rule of %s mm in %s, closed %s.", num(rain, 1),
		units.Hours(span), pct(closure.Within(cs, log[0].At, end)/span, 1), num(*trigger, 0), units.Hours(within.Hours()), units.Hours(shut.Hours()))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
