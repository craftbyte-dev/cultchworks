package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/costing"
	"github.com/craftbyte-dev/cultchworks/farm"
)

func init() {
	register("cost", command{
		about:   "price what each lot has cost to grow, and what each dozen it holds or gave has cost",
		usage:   "cultchworks cost RECORD.json --prices PRICES.json [--on DATE] [--price AMOUNT] [--format F]",
		example: "cultchworks cost examples/saltings.json --prices examples/costs.json --on 2025-01-31 --price 6.50",
		run:     costCommand,
	})
}

func readPrices(path string) (costing.Prices, error) { return readFile(path, costing.Read) }

// costLine is what one lot has cost.
type costLine struct {
	lot   farm.Lot
	cost  costing.Cost
	dozen float64
}

// costLots prices every lot placed by a day, and the lots together.
func costLots(rec farm.Farm, prices costing.Prices, on time.Time) ([]costLine, costing.Cost, error) {
	var lines []costLine
	var total costing.Cost
	for _, l := range rec.Lots {
		if l.PlacedOn().After(on) {
			continue
		}
		cost, err := costing.For(prices, l, on)
		if err != nil {
			return nil, total, err
		}
		lines = append(lines, costLine{l, cost, costing.PerDozen(cost, l.On(on))})
		total = total.Add(cost)
	}
	return lines, total, nil
}

// money writes an amount with its currency.
func money(p costing.Prices, v float64) string { return p.Currency + num(v, 2) }

func costCommand(c *call) error {
	fs := c.options()
	pricesPath := fs.String("prices", "", "the farm's prices")
	onText := fs.String("on", "", "the day to price to; the record's last day if not given")
	priceText := fs.String("price", "", "what a dozen sells for: a lot costing more is a finding")
	f := formatFlag(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if len(words) != 1 || *pricesPath == "" {
		return usagef("give one farm record and its --prices")
	}
	sale := 0.0
	if *priceText != "" {
		if sale, err = strconv.ParseFloat(strings.TrimSpace(*priceText), 64); err != nil || !(sale > 0) || sale > 1e6 {
			return usagef("--price: %q is not what a dozen sells for", *priceText)
		}
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	prices, err := readPrices(*pricesPath)
	if err != nil {
		return err
	}
	on, err := recordDay(*onText, rec)
	if err != nil {
		return err
	}
	lines, total, err := costLots(rec, prices, on)
	if err != nil {
		return fmt.Errorf("%s: %w", *pricesPath, err)
	}
	var findings []string
	for _, x := range lines {
		if sale > 0 && x.dozen > sale {
			findings = append(findings, fmt.Sprintf("%s has cost %s a dozen, over the %s it sells at", x.lot.ID,
				money(prices, x.dozen), money(prices, sale)))
		}
	}
	if f.json() {
		rows := []map[string]any{}
		for _, x := range lines {
			rows = append(rows, map[string]any{"lot": x.lot.ID, "seed": fixed(x.cost.Seed, 2), "gear": fixed(x.cost.Gear, 2),
				"bag_years": fixed(x.cost.BagYears, 2), "grading": fixed(x.cost.Grading, 2), "depuration": fixed(x.cost.Depuration, 2),
				"total": fixed(x.cost.Total(), 2), "per_dozen": fixed(x.dozen, 2)})
		}
		return emit(c.out, map[string]any{"on": on.Format(dateLayout), "currency": prices.Currency, "lots": rows,
			"total": fixed(total.Total(), 2), "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"lot", "species", "seed", "bags and labour", "grading", "purifying", "total", "a dozen"}}
	for _, x := range lines {
		dozen := "none left"
		if x.dozen > 0 {
			dozen = money(prices, x.dozen)
		}
		t.add(x.lot.ID, x.lot.Species, money(prices, x.cost.Seed), money(prices, x.cost.Gear), money(prices, x.cost.Grading),
			money(prices, x.cost.Depuration), money(prices, x.cost.Total()), dozen)
	}
	t.say("%s on %s: %s, of which %s on %s bag-years at %s each.", rec.Name, on.Format(dateLayout), money(prices, total.Total()),
		money(prices, total.Gear), num(total.BagYears, 1), money(prices, prices.PerBagYear()))
	t.say("A dozen is costed on what is alive and what was harvested; mussels and clams take no bags.")
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
