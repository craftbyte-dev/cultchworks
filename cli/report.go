package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/costing"
	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/forecast"
	"github.com/craftbyte-dev/cultchworks/inventory"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("report", command{
		about: "write a season report from a farm record in Markdown: stock, harvests, survival, advice, costs, sampling and the forecast",
		usage: "cultchworks report RECORD.json [--on DATE] [--water T,...x12 | --log TEMPS.csv] [--prices PRICES.json]\n" +
			"       [--ecoli RESULTS.csv] [--toxins RESULTS.csv] [--counts COUNTS.csv] [--out FILE] [--units U]",
		example: "cultchworks report examples/saltings.json --log examples/bay3-temps.csv --on 2025-01-31",
		run:     reportCommand,
	})
}

// mdTable writes a Markdown table.
func mdTable(w io.Writer, columns []string, rows [][]string) {
	cell := func(c []string) string {
		esc := make([]string, len(c))
		for i, s := range c {
			esc[i] = strings.ReplaceAll(s, "|", `\|`)
		}
		return "| " + strings.Join(esc, " | ") + " |\n"
	}
	fmt.Fprint(w, cell(columns))
	fmt.Fprintf(w, "|%s\n", strings.Repeat("---|", len(columns)))
	for _, r := range rows {
		fmt.Fprint(w, cell(r))
	}
	fmt.Fprintln(w)
}

func reportCommand(c *call) error {
	fs := c.options()
	onText := fs.String("on", "", "the day the report is to; the record's last day if not given")
	waterText := fs.String("water", "", "twelve monthly sea temperatures, for the forecast")
	logPath := fs.String("log", "", "a sea temperature log, for the forecast")
	pricesPath := fs.String("prices", "", "the farm's prices, for what each lot has cost")
	ecoliPath := fs.String("ecoli", "", "the E. coli results, to check the year's sampling")
	toxinsPath := fs.String("toxins", "", "the biotoxin results, to check the year's sampling")
	countsPath := fs.String("counts", "", "the harmful algae counts, to check the year's sampling")
	out := fs.String("out", "", "write the report to a file instead of here")
	u := unitsFlag(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	us, err := u()
	if err != nil {
		return err
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	if ps := farm.Check(rec); len(ps) > 0 {
		return fmt.Errorf("%s: %s; lint it and put them right before a report", words[0], count(len(ps), "problem"))
	}
	on, err := recordDay(*onText, rec)
	if err != nil {
		return err
	}
	var prices *costing.Prices
	if *pricesPath != "" {
		p, err := readPrices(*pricesPath)
		if err != nil {
			return err
		}
		prices = &p
	}
	got, err := readSamples(*ecoliPath, *toxinsPath, *countsPath)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s\n\nThe farm on %s.\n\n", rec.Name, on.Format(dateLayout))
	reportStock(&b, rec, on, us)
	reportHarvests(&b, rec, on, us)
	reportAdvice(&b, rec, on)
	if prices != nil {
		if err := reportCosts(&b, rec, on, *prices); err != nil {
			return fmt.Errorf("%s: %w", *pricesPath, err)
		}
	}
	if len(got.taken) > 0 {
		if err := reportSampling(&b, rec, on, got); err != nil {
			return err
		}
	}
	if *waterText != "" || *logPath != "" {
		w, source, err := waterFor(*waterText, *logPath)
		if err != nil {
			return err
		}
		rs, err := forecast.For(rec, w, on, 365, 0.1)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "## The year ahead\n\nGrown in %s, losing a tenth of the stock a year.\n\n", source)
		var rows [][]string
		for _, m := range forecast.Months(rs) {
			rows = append(rows, []string{m.Start.Format("Jan 2006"), num(float64(m.Lots), 0), num(m.Count, 0),
				us.Tonnage(m.Kg, 2)})
		}
		if len(rows) == 0 {
			fmt.Fprint(&b, "No lot reaches market length in the year.\n\n")
		} else {
			mdTable(&b, []string{"month", "lots ready", "count", "weight"}, rows)
		}
	}
	if *out == "" {
		_, err := c.out.Write(b.Bytes())
		return err
	}
	if err := os.WriteFile(*out, b.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Wrote %s.\n", *out)
	return nil
}

func reportStock(b *bytes.Buffer, rec farm.Farm, on time.Time, u units.System) {
	fmt.Fprint(b, "## Stock\n\n")
	var rows [][]string
	for _, l := range rec.Lots {
		if l.PlacedOn().After(on) {
			continue
		}
		s := l.On(on)
		if s.Alive < 1 {
			continue
		}
		ready := 0.0
		if sp, err := species.Find(l.Species); err == nil {
			for _, band := range inventory.Split(sp, s.Alive, s.Size) {
				if band.Grade != inventory.Undersize {
					ready += band.Count
				}
			}
		}
		rows = append(rows, []string{l.ID, l.Species, s.Area, num(float64(s.Alive), 0), u.ShellLength(s.Size / 1000),
			pct(ready/float64(s.Alive), 0), pct(s.Survival(l.Count), 0)})
	}
	if len(rows) == 0 {
		fmt.Fprint(b, "No stock alive.\n\n")
		return
	}
	mdTable(b, []string{"lot", "species", "area", "alive", "size", "at a size to sell", "survival"}, rows)
}

func reportHarvests(b *bytes.Buffer, rec farm.Farm, on time.Time, u units.System) {
	fmt.Fprint(b, "## Harvests\n\n")
	type month struct {
		n  int
		kg float64
	}
	by := map[string]*month{}
	var keys []string
	for _, h := range rec.Harvests(time.Time{}, on) {
		k := h.Day().Format("2006-01")
		if by[k] == nil {
			by[k] = &month{}
			keys = append(keys, k)
		}
		by[k].n += h.Event.Count
		by[k].kg += h.Event.Kg
	}
	if len(keys) == 0 {
		fmt.Fprint(b, "Nothing harvested yet.\n\n")
		return
	}
	sort.Strings(keys)
	var rows [][]string
	total := month{}
	for _, k := range keys {
		m := by[k]
		rows = append(rows, []string{k, num(float64(m.n), 0), u.Tonnage(m.kg, 2)})
		total.n += m.n
		total.kg += m.kg
	}
	mdTable(b, []string{"month", "count", "weight"}, rows)
	fmt.Fprintf(b, "In all %s, %s.\n\n", num(float64(total.n), 0), u.Tonnage(total.kg, 2))
}

func reportAdvice(b *bytes.Buffer, rec farm.Farm, on time.Time) {
	fmt.Fprint(b, "## Worth a look\n\n")
	states := map[string]farm.State{}
	for _, l := range rec.Lots {
		if !l.PlacedOn().After(on) {
			states[l.ID] = l.On(on)
		}
	}
	advice := append(farm.Advice(rec, on), overfull(rec, on, states)...)
	if len(advice) == 0 {
		fmt.Fprint(b, "Nothing.\n\n")
		return
	}
	for _, p := range advice {
		fmt.Fprintf(b, "- %s\n", p)
	}
	fmt.Fprintln(b)
}

func reportCosts(b *bytes.Buffer, rec farm.Farm, on time.Time, p costing.Prices) error {
	lines, total, err := costLots(rec, p, on)
	if err != nil {
		return err
	}
	fmt.Fprint(b, "## Costs\n\n")
	if len(lines) == 0 {
		fmt.Fprint(b, "Nothing placed yet.\n\n")
		return nil
	}
	var rows [][]string
	for _, x := range lines {
		dozen := "none left"
		if x.dozen > 0 {
			dozen = money(p, x.dozen)
		}
		rows = append(rows, []string{x.lot.ID, money(p, x.cost.Seed), money(p, x.cost.Gear), money(p, x.cost.Grading),
			money(p, x.cost.Depuration), money(p, x.cost.Total()), dozen})
	}
	mdTable(b, []string{"lot", "seed", "bags and labour", "grading", "purifying", "total", "a dozen"}, rows)
	fmt.Fprintf(b, "In all %s, of which %s on %s bag-years.\n\n", money(p, total.Total()), money(p, total.Gear),
		num(total.BagYears, 1))
	return nil
}

// reportSampling checks the year up to the report's day against the monitoring plan, for
// every area of the farm.
func reportSampling(b *bytes.Buffer, rec farm.Farm, on time.Time, got samples) error {
	fmt.Fprint(b, "## Sampling\n\n")
	areas := make([]string, len(rec.Areas))
	for i, a := range rec.Areas {
		areas[i] = a.Name
	}
	end := on.AddDate(0, 0, 1)
	rows, misses, spans, err := got.check(areas, func(string) (time.Time, time.Time) { return end.AddDate(-1, 0, 0), end })
	if err != nil {
		// A year has whole periods of every test, and is never too long to check.
		return err
	}
	fmt.Fprintf(b, "Checked %s.\n\n", joinWords(spans))
	var cells [][]string
	for _, r := range rows {
		cells = append(cells, []string{r.area, r.test, num(float64(r.periods), 0),
			pct(float64(r.periods-r.missing)/float64(r.periods), 0), num(float64(r.missing), 0)})
	}
	mdTable(b, []string{"area", "test", "periods", "sampled", "missing"}, cells)
	findings := sampleFindings(rows, misses)
	if len(findings) == 0 {
		fmt.Fprint(b, "Every period sampled.\n\n")
		return nil
	}
	for _, x := range findings {
		fmt.Fprintf(b, "- %s\n", capital(x)+".")
	}
	fmt.Fprintln(b)
	return nil
}
