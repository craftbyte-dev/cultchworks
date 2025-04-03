package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/craftbyte-dev/cultchworks/toxins"
)

func init() {
	register("toxins", command{
		about: "follow each area's biotoxin results: which are shut, for which toxin, and when they opened again",
		usage: "cultchworks toxins RESULTS.csv [--on DATE] [--apart TIME] [--stale TIME] [--history]\n" +
			"       [--format F]",
		example: "cultchworks toxins examples/toxin-results.csv --history",
		run:     toxinsCommand,
	})
}

func readToxins(path string) ([]toxins.Result, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	rs, err := toxins.Read(fh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rs, nil
}

// toxinResult writes a result with its share of the limit.
func toxinResult(r toxins.Result) string {
	switch {
	case r.Area == "":
		return "none"
	case !r.Detected:
		return "<LOD"
	}
	return fmt.Sprintf("%s (%s)", toxinValue(r.Value, r.Toxin), pct(r.Value/r.Toxin.Limit, 0))
}

// toxinValue writes a result to the places its laboratory reports: tenths for domoic acid
// in mg, whole numbers for the toxins counted in µg.
func toxinValue(v float64, t toxins.Toxin) string {
	if t.Limit >= 100 {
		return num(v, 0)
	}
	return num(v, 1)
}

func toxinsCommand(c *call) error {
	fs := c.options()
	onText := fs.String("on", "", "the day to report on; the last result's day if not given")
	apartText := fs.String("apart", "7d", "how far apart the two clear results that open an area must be")
	staleText := fs.String("stale", "14d", "an area with no result for this long is flagged")
	history := fs.Bool("history", false, "list every closure instead of where each area stands")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one results file")
	}
	apart, err := hoursOption("apart", *apartText)
	if err != nil {
		return err
	}
	stale, err := hoursOption("stale", *staleText)
	if err != nil {
		return err
	}
	all, err := readToxins(words[0])
	if err != nil {
		return err
	}
	on := all[len(all)-1].Day
	if *onText != "" {
		if on, err = date("on", *onText); err != nil {
			return err
		}
	}
	if on.Before(all[0].Day) {
		return fmt.Errorf("%s has no result on or before %s", words[0], on.Format(dateLayout))
	}
	// Only the results back by the day count, or a closure would quote a peak or an
	// opening that had not happened yet.
	upto := all[:0:0]
	for _, r := range all {
		if !r.Day.After(on) {
			upto = append(upto, r)
		}
	}
	cs := toxins.Closures(upto, apart)
	if *history {
		return toxinHistory(c, f, cs, on)
	}
	var findings []string
	type row struct {
		area   string
		shut   []toxins.Closure
		latest []toxins.Result
		last   time.Time
	}
	var rows []row
	for _, area := range toxins.Areas(all) {
		r := row{area: area, shut: toxins.Shut(cs, on), latest: toxins.Latest(all, area, on)}
		shut := r.shut[:0:0]
		for _, x := range r.shut {
			if x.Area == area {
				shut = append(shut, x)
			}
		}
		r.shut = shut
		for _, l := range r.latest {
			if l.Area != "" && l.Day.After(r.last) {
				r.last = l.Day
			}
		}
		if r.last.IsZero() {
			continue
		}
		for _, x := range r.shut {
			findings = append(findings, fmt.Sprintf("%s is shut for %s since %s, at most %s %s", area, x.Toxin.Name,
				x.From.Format(dateLayout), toxinValue(x.Peak.Value, x.Toxin), x.Toxin.Unit))
		}
		if on.Sub(r.last) > stale {
			findings = append(findings, fmt.Sprintf("%s has no result since %s, %s before %s", area,
				r.last.Format(dateLayout), count(int(on.Sub(r.last).Hours()/24), "day"), on.Format(dateLayout)))
		}
		rows = append(rows, r)
	}
	if f.json() {
		var out []map[string]any
		for _, r := range rows {
			doc := map[string]any{"area": r.area, "open": len(r.shut) == 0, "last_sampled": r.last.Format(dateLayout)}
			var shut []string
			for _, x := range r.shut {
				shut = append(shut, x.Toxin.Name)
			}
			doc["shut_for"] = listOf(shut...)
			for i, t := range toxins.Toxins {
				if l := r.latest[i]; l.Area != "" {
					doc[t.Name] = map[string]any{"day": l.Day.Format(dateLayout), "value": fixed(l.Value, 2),
						"detected": l.Detected}
				}
			}
			out = append(out, doc)
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "areas": out, "findings": listOf(findings...)},
			findings)
	}
	t := table{columns: []string{"area", "status"}}
	for _, x := range toxins.Toxins {
		t.columns = append(t.columns, x.Name)
	}
	t.columns = append(t.columns, "last sampled")
	for _, r := range rows {
		status := "open"
		for _, x := range r.shut {
			if status == "open" {
				status = "shut for " + x.Toxin.Name
			} else {
				status += ", " + x.Toxin.Name
			}
		}
		cells := []string{r.area, status}
		for _, l := range r.latest {
			cells = append(cells, toxinResult(l))
		}
		t.add(append(cells, r.last.Format(dateLayout))...)
	}
	t.say("Where each area stands on %s; the share of the limit in brackets. An area opens on two clear results "+
		"%s apart.", on.Format(dateLayout), count(int(apart.Hours()/24), "day"))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

func toxinHistory(c *call, f *form, cs []toxins.Closure, on time.Time) error {
	var findings []string
	for _, x := range cs {
		if !x.Open() {
			findings = append(findings, fmt.Sprintf("%s is still shut for %s", x.Area, x.Toxin.Name))
		}
	}
	opened := func(x toxins.Closure) (string, float64) {
		if !x.Open() {
			return "", on.Sub(x.From).Hours() / 24
		}
		return x.To.Format(dateLayout), x.To.Sub(x.From).Hours() / 24
	}
	if f.json() {
		var out []map[string]any
		for _, x := range cs {
			to, days := opened(x)
			out = append(out, map[string]any{"area": x.Area, "toxin": x.Toxin.Name, "shut": x.From.Format(dateLayout),
				"opened": to, "days": days, "peak": fixed(x.Peak.Value, 2), "peak_day": x.Peak.Day.Format(dateLayout)})
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "closures": out,
			"findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"area", "toxin", "shut", "opened", "days", "most found"}}
	total := 0.0
	for _, x := range cs {
		to, days := opened(x)
		if to == "" {
			to = "still shut"
		}
		total += days
		t.add(x.Area, x.Toxin.Name, x.From.Format(dateLayout), to, num(days, 0),
			fmt.Sprintf("%s %s on %s", toxinValue(x.Peak.Value, x.Toxin), x.Toxin.Unit, x.Peak.Day.Format(dateLayout)))
	}
	t.say("%s to %s, %s shut in all.", count(len(cs), "closure"), on.Format(dateLayout), count(int(total), "area day"))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
