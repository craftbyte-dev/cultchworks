package cli

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/cultchworks/crew"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("crew", command{
		about: "plan the crew's hours: a grading run in the shed, and turning bags on the trestles while the tide is out",
		usage: "cultchworks crew --people N [--oysters N --machine N --rate N] [--shed-day TIME]\n" +
			"       [--bags N --bag-rate N --site SITE.json --from DATE --below HEIGHT [--days N] [--day HH:MM-HH:MM]\n" +
			"       [--least TIME]] [--format F] [--units U]",
		example: "cultchworks crew --people 4 --oysters 120000 --machine 15000 --rate 3000 --bags 600 --bag-rate 40 " +
			"--site examples/bay3-tide.json --from 2025-03-01 --below 1.4m",
		run: crewCommand,
	})
}

func crewCommand(c *call) error {
	fs := c.options()
	people := fs.Int("people", 0, "the crew")
	oysters := fs.Float64("oysters", 0, "the oysters to grade in the shed")
	machine := fs.Float64("machine", 0, "the grader's pace, oysters an hour")
	rate := fs.Float64("rate", 0, "the oysters an hour one person feeds and bags")
	shedDayText := fs.String("shed-day", "8h", "the hours a day the shed runs")
	bags := fs.Float64("bags", 0, "the bags to turn on the trestles")
	bagRate := fs.Float64("bag-rate", 0, "the bags an hour one person turns")
	sitePath := fs.String("site", "", "the tide site, for the hours the trestles are out of the water")
	fromText := fs.String("from", "", "the first day on the trestles")
	belowText := fs.String("below", "", "the level the water must be under to work the trestles")
	days := fs.Int("days", 14, "the days to plan the trestle work over")
	dayText := fs.String("day", "06:00-18:00", "the working hours")
	leastText := fs.String("least", "1h", "a window shorter than this is not worth going out for")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *people < 1 || *people > 200 {
		return usagef("--people: give the crew, 1 to 200")
	}
	shed, field := *oysters > 0, *bags > 0
	if !shed && !field {
		return usagef("give --oysters for the shed or --bags for the trestles, or both")
	}
	var findings []string
	t := table{columns: []string{"job", "pace", "hours", "done"}}
	doc := map[string]any{"people": *people}
	if shed {
		if !(*machine > 0 && *machine <= 1e6) || !(*rate > 0 && *rate <= 1e5) || *oysters > 1e9 {
			return usagef("the shed needs --machine and --rate, oysters an hour, above zero")
		}
		shedDay, err := hoursOption("shed-day", *shedDayText)
		if err != nil {
			return err
		}
		if shedDay > 24*time.Hour {
			return usagef("--shed-day: at most 24 hours")
		}
		s := crew.Shed{Oysters: *oysters, Machine: *machine, People: *people, Rate: *rate}
		shedDays := s.Hours() / shedDay.Hours()
		t.add("grading", num(s.Pace(), 0)+" an hour", num(s.Hours(), 1), fmt.Sprintf("%s shed days", num(shedDays, 1)))
		doc["shed"] = map[string]any{"pace": s.Pace(), "hours": fixed(s.Hours(), 2), "shed_days": fixed(shedDays, 2),
			"machine_bound": s.MachineBound(), "idle": fixed(s.Idle(), 4)}
		if s.Idle() > 0.25 {
			if s.MachineBound() {
				need := int(math.Ceil(*machine / *rate))
				findings = append(findings, fmt.Sprintf("the crew stand idle %s of the time waiting on the grader: "+
					"a crew of %d would keep up with it", pct(s.Idle(), 0), need))
			} else {
				findings = append(findings, fmt.Sprintf("the grader stands idle %s of the time: the crew cannot "+
					"feed it", pct(s.Idle(), 0)))
			}
		}
	}
	if field {
		if !(*bagRate > 0 && *bagRate <= 1000) || *bags > 1e7 {
			return usagef("the trestles need --bag-rate, bags an hour one person turns")
		}
		if *sitePath == "" || *fromText == "" || *belowText == "" {
			return usagef("the trestles need --site, --from and --below for the tide")
		}
		from, err := date("from", *fromText)
		if err != nil {
			return err
		}
		if *days < 1 || *days > 92 {
			return usagef("--days: plan over 1 to 92 days")
		}
		level, err := units.Parse(*belowText, units.Length)
		if err != nil {
			return usagef("--below: %v", err)
		}
		start, end, err := workingDay(*dayText)
		if err != nil {
			return err
		}
		least, err := units.Parse(*leastText, units.Duration)
		if err != nil || !(least >= 0) {
			return usagef("--least: %q is not a length of time", *leastText)
		}
		site, err := readSite(*sitePath)
		if err != nil {
			return err
		}
		var slots []crew.Slot
		for d := 0; d < *days; d++ {
			day := from.AddDate(0, 0, d)
			for _, w := range site.Below(day.Add(start), day.Add(end), level) {
				slots = append(slots, crew.Slot{From: w.From, To: w.To})
			}
		}
		need := *bags / (float64(*people) * *bagRate)
		uses, left := crew.Fill(slots, need, least)
		done := "not in " + count(*days, "day")
		if left == 0 {
			done = crew.Done(uses).Format("Mon 02 Jan 15:04")
		} else {
			findings = append(findings, fmt.Sprintf("the windows in %s hold %s of the %s the bags need: more hands "+
				"or more days", count(*days, "day"), units.Hours(need-left), units.Hours(need)))
		}
		t.add("turning bags", num(float64(*people)**bagRate, 0)+" bags an hour", num(need, 1), done)
		for _, u := range uses {
			t.add("  on the trestles", u.From.Format("Mon 02 Jan 15:04"), num(u.Hours, 1), "")
		}
		var trips []map[string]any
		for _, u := range uses {
			trips = append(trips, map[string]any{"from": u.From.Format("2006-01-02 15:04"), "hours": fixed(u.Hours, 2)})
		}
		doc["trestles"] = map[string]any{"hours": fixed(need, 2), "left": fixed(left, 2), "trips": trips}
	}
	if f.json() {
		doc["findings"] = listOf(findings...)
		return emit(c.out, doc, findings)
	}
	t.say("A crew of %d.", *people)
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
