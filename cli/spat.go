package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/cultchworks/spat"
)

func init() {
	register("spat", command{
		about: "plan a remote set: the spat a batch of eyed larvae gives, or the larvae and cultch a target needs",
		usage: "cultchworks spat (--eyed N --bags N | --target N) [--set PERCENT] [--loss PERCENT] [--days N]\n" +
			"       [--per-bag N] [--per-shell N] [--format F]",
		example: "cultchworks spat --eyed 2e6 --bags 240 --set 30 --loss 1 --days 56",
		run:     spatCommand,
	})
}

func spatCommand(c *call) error {
	fs := c.options()
	eyed := fs.Float64("eyed", 0, "the eyed larvae let into the setting tank")
	bags := fs.Float64("bags", 0, "the bags of cultch in the tank")
	target := fs.Float64("target", 0, "the spat wanted alive at the end, to work out the larvae and bags")
	setPct := fs.Float64("set", 25, "the percent of the larvae that set")
	lossPct := fs.Float64("loss", 1, "the percent of the spat that die each day after setting")
	days := fs.Int("days", 56, "the days in the nursery after setting")
	perBag := fs.Float64("per-bag", 250, "the shells in a bag of cultch")
	perShell := fs.Float64("per-shell", 10, "the spat a shell should carry, for the bags a target needs")
	f := formatFlag(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	switch {
	case !(*setPct > 0 && *setPct <= 100):
		return usagef("--set: give a percent from above 0 to 100")
	case !(*lossPct >= 0 && *lossPct < 50):
		return usagef("--loss: give a percent a day from 0 to under 50")
	case *days < 0 || *days > 365:
		return usagef("--days: give 0 to 365 days")
	case !(*perBag >= 1 && *perBag <= 10000):
		return usagef("--per-bag: give the shells in a bag, 1 to 10000")
	case !(*perShell >= 1 && *perShell <= 200):
		return usagef("--per-shell: give the spat a shell carries, 1 to 200")
	}
	set, loss := *setPct/100, *lossPct/100
	if (*target > 0) == (*eyed > 0) {
		return usagef("give --eyed and --bags, or --target, one of them")
	}
	if *target > 0 {
		if *target > 1e9 || *bags > 0 {
			return usagef("--target: give the spat wanted, up to 1e9, without --bags")
		}
		n, err := spat.EyedFor(*target, set, loss, *days)
		if err != nil {
			return usagef("%v", err)
		}
		p := spat.Plan{Eyed: n, SetRate: set, Loss: loss}
		need := spat.BagsFor(p.Set(), *perBag, *perShell)
		if f.json() {
			return emit(c.out, map[string]any{"target": *target, "days": *days, "eyed": math.Ceil(n), "set": fixed(p.Set(), 0),
				"bags": need, "findings": []string{}}, nil)
		}
		t := table{columns: []string{"figure", "value"}}
		t.add("eyed larvae to buy", num(math.Ceil(n), 0))
		t.add("spat that set", num(p.Set(), 0))
		t.add("bags of cultch", fmt.Sprintf("%s at %s spat a shell", num(need, 0), num(*perShell, 0)))
		t.say("For %s spat alive %s after setting, %s of the larvae setting and %s of the spat lost a day.",
			num(*target, 0), count(*days, "day"), pct(set, 0), pct(loss, 1))
		return f.show(c.out, t)
	}
	if !(*eyed <= 1e10) {
		return usagef("--eyed: give up to 1e10 larvae")
	}
	if !(*bags >= 1 && *bags <= 1e5) {
		return usagef("--bags: give the bags of cultch in the tank, 1 to 100000")
	}
	p := spat.Plan{Eyed: *eyed, SetRate: set, Loss: loss, Bags: *bags, PerBag: *perBag}
	var findings []string
	switch ps := p.PerShell(); {
	case ps > spat.Crowded:
		findings = append(findings, fmt.Sprintf("%s spat a shell is crowded: add cultch, about %s bags at %s a shell",
			num(ps, 1), num(spat.BagsFor(p.Set(), *perBag, *perShell), 0), num(*perShell, 0)))
	case ps < spat.Thin:
		findings = append(findings, fmt.Sprintf("%s spat a shell wastes cultch: fewer bags or more larvae", num(ps, 1)))
	}
	if f.json() {
		var weeks []map[string]any
		for d := 0; d <= *days; d += 7 {
			weeks = append(weeks, map[string]any{"day": d, "alive": fixed(p.Alive(d), 0)})
		}
		return emit(c.out, map[string]any{"set": fixed(p.Set(), 0), "per_shell": fixed(p.PerShell(), 2),
			"alive": fixed(p.Alive(*days), 0), "weeks": weeks, "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"day", "spat alive", "of the set"}}
	for d := 0; d <= *days; d += 7 {
		t.add(num(float64(d), 0), num(p.Alive(d), 0), pct(p.Alive(d)/p.Set(), 0))
	}
	if *days%7 != 0 {
		t.add(num(float64(*days), 0), num(p.Alive(*days), 0), pct(p.Alive(*days)/p.Set(), 0))
	}
	lost := "none are lost"
	if h := spat.HalfLife(loss); !math.IsInf(h, 1) {
		lost = "half are lost in " + count(int(math.Round(h)), "day")
	}
	t.say("%s eyed larvae set %s spat, %s a shell on %s bags; %s.", num(*eyed, 0), num(p.Set(), 0),
		num(p.PerShell(), 1), num(*bags, 0), lost)
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
