package sampling_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/sampling"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestASeasonCanRunOverTheNewYear(t *testing.T) {
	summer := sampling.Rule{From: time.April, To: time.October, In: sampling.Weekly, Out: sampling.Monthly}
	winter := sampling.Rule{From: time.November, To: time.February, In: sampling.Weekly, Out: sampling.Monthly}
	for m, want := range map[time.Month][2]sampling.Every{
		time.March:    {sampling.Monthly, sampling.Monthly},
		time.April:    {sampling.Weekly, sampling.Monthly},
		time.October:  {sampling.Weekly, sampling.Monthly},
		time.November: {sampling.Monthly, sampling.Weekly},
		time.January:  {sampling.Monthly, sampling.Weekly},
		time.February: {sampling.Monthly, sampling.Weekly},
	} {
		if got := [2]sampling.Every{summer.At(m), winter.At(m)}; got != want {
			t.Errorf("%s: %v, not %v", m, got, want)
		}
	}
	if sampling.Fortnightly.String() != "fortnightly" || sampling.Every(9).String() != "every(9)" {
		t.Error(sampling.Every(9))
	}
}

func periods(ps []sampling.Period) string {
	var out []string
	for _, p := range ps {
		out = append(out, fmt.Sprintf("%s..%s %s", p.From.Format("01-02"), p.To.AddDate(0, 0, -1).Format("01-02"), p.Every))
	}
	return strings.Join(out, " ")
}

func TestPeriods(t *testing.T) {
	r := sampling.Rules[1] // biotoxins: weekly April to October, monthly otherwise
	// From a Wednesday the first week is cut short; October's last week stops at the month
	// end, where the frequency changes.
	if got := periods(r.Periods(day("2025-10-15"), day("2026-01-01"))); got !=
		"10-15..10-19 weekly 10-20..10-26 weekly 10-27..10-31 weekly 11-01..11-30 monthly 12-01..12-31 monthly" {
		t.Errorf("%s", got)
	}
	// Out of season a period starts mid-month where the plan does.
	if got := periods(r.Periods(day("2025-02-10"), day("2025-04-10"))); got !=
		"02-10..02-28 monthly 03-01..03-31 monthly 04-01..04-06 weekly 04-07..04-09 weekly" {
		t.Errorf("%s", got)
	}
	// A stub of a period left before the season changes joins the one before it: the
	// algae's last fortnight takes in 31 March, October 2023's last week its Monday and
	// Tuesday.
	if got := periods(sampling.Rules[2].Periods(day("2025-03-03"), day("2025-04-10"))); got !=
		"03-03..03-16 fortnightly 03-17..03-31 fortnightly 04-01..04-06 weekly 04-07..04-09 weekly" {
		t.Errorf("%s", got)
	}
	if got := periods(r.Periods(day("2023-10-16"), day("2023-12-01"))); got !=
		"10-16..10-22 weekly 10-23..10-31 weekly 11-01..11-30 monthly" {
		t.Errorf("%s", got)
	}
	// So does a stub where a plan or a season starts: a plan from a Saturday, and
	// November's first fortnight, which would be its first weekend alone.
	if got := periods(r.Periods(day("2025-04-05"), day("2025-04-21"))); got != "04-05..04-13 weekly 04-14..04-20 weekly" {
		t.Errorf("%s", got)
	}
	if got := periods(sampling.Rules[2].Periods(day("2025-10-20"), day("2025-12-01"))); got !=
		"10-20..10-26 weekly 10-27..10-31 weekly 11-01..11-16 fortnightly 11-17..11-30 fortnightly" {
		t.Errorf("%s", got)
	}
	// Fortnights run from the Monday of the plan's first week, here 30 December.
	if got := periods(sampling.Rules[2].Periods(day("2025-01-01"), day("2025-02-20"))); got !=
		"01-01..01-12 fortnightly 01-13..01-26 fortnightly 01-27..02-09 fortnightly 02-10..02-19 fortnightly" {
		t.Errorf("%s", got)
	}
	// A month is never asked twice of a monthly test, and periods tile the plan.
	for _, rule := range sampling.Rules {
		ps := rule.Periods(day("2024-12-18"), day("2026-02-03"))
		if !ps[0].From.Equal(day("2024-12-18")) || !ps[len(ps)-1].To.Equal(day("2026-02-03")) {
			t.Errorf("%s: %s", rule.Test, periods(ps))
		}
		for i := 1; i < len(ps); i++ {
			if !ps[i].From.Equal(ps[i-1].To) || !ps[i].To.After(ps[i].From) {
				t.Fatalf("%s: a gap or an overlap at %d", rule.Test, i)
			}
		}
	}
}

func everyDay(time.Time, string) bool { return true }

func TestOneTripTakesEverySampleItCan(t *testing.T) {
	visits, misses, err := sampling.Plan([]string{"Bay", "Creek"}, day("2025-04-01"), day("2025-04-15"), sampling.Rules, everyDay)
	if err != nil || len(misses) != 0 {
		t.Fatal(err, misses)
	}
	var got []string
	for _, v := range visits {
		got = append(got, v.Day.Format("01-02")+" "+v.Area+": "+strings.Join(v.Tests, ", "))
	}
	want := []string{
		"04-01 Bay: E. coli, biotoxins, phytoplankton", "04-01 Creek: E. coli, biotoxins, phytoplankton",
		"04-07 Bay: biotoxins, phytoplankton", "04-07 Creek: biotoxins, phytoplankton",
		"04-14 Bay: biotoxins, phytoplankton", "04-14 Creek: biotoxins, phytoplankton",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s", strings.Join(got, "\n"))
	}
	if n := sampling.Samples(visits); n != 14 {
		t.Errorf("%d samples", n)
	}
}

// A monthly sample waits for the month's first trip rather than taking a day of its own.
func TestAMonthlySampleRidesAlong(t *testing.T) {
	// Fortnightly algae in winter: trips on 13 and 27 January, then 10 February. February's
	// E. coli and biotoxins wait for the 10th though the 3rd was a fine day.
	visits, _, err := sampling.Plan([]string{"Bay"}, day("2025-01-13"), day("2025-03-01"), sampling.Rules, everyDay)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range visits {
		got = append(got, v.Day.Format("01-02")+" "+strings.Join(v.Tests, ", "))
	}
	if strings.Join(got, "|") != "01-13 E. coli, biotoxins, phytoplankton|01-27 phytoplankton|02-10 E. coli, biotoxins, phytoplankton|02-24 phytoplankton" {
		t.Errorf("%s", strings.Join(got, "|"))
	}
}

// Each period of each test in each area holds one sample or one miss, never both.
func TestEveryPeriodIsSampledOrMissed(t *testing.T) {
	// Fit only on Tuesdays, and the Creek never in May.
	good := func(d time.Time, area string) bool {
		return d.Weekday() == time.Tuesday && !(area == "Creek" && d.Month() == time.May)
	}
	areas := []string{"Bay", "Creek"}
	from, to := day("2025-03-20"), day("2025-07-04")
	visits, misses, err := sampling.Plan(areas, from, to, sampling.Rules, good)
	if err != nil {
		t.Fatal(err)
	}
	for _, area := range areas {
		for _, r := range sampling.Rules {
			for _, p := range r.Periods(from, to) {
				n := 0
				for _, v := range visits {
					for _, x := range v.Tests {
						if v.Area == area && x == r.Test && p.Contains(v.Day) {
							n++
							if !good(v.Day, area) {
								t.Errorf("%s on an unfit day %s", area, v.Day)
							}
						}
					}
				}
				for _, m := range misses {
					if m.Area == area && m.Test == r.Test && m.Period == p {
						n += 10
					}
				}
				if n != 1 && n != 10 {
					t.Errorf("%s %s %v: %d", area, r.Test, p, n)
				}
			}
		}
	}
	// The Creek misses May's E. coli, and its biotoxins and algae each week starting in
	// May; the Bay has a Tuesday in every period.
	var got []string
	for _, m := range misses {
		got = append(got, m.Area+" "+m.Test+" "+m.Period.From.Format("01-02"))
	}
	if joined := strings.Join(got, "|"); joined != "Creek E. coli 05-01|Creek biotoxins 05-05|Creek phytoplankton 05-05|"+
		"Creek biotoxins 05-12|Creek phytoplankton 05-12|Creek biotoxins 05-19|Creek phytoplankton 05-19|"+
		"Creek biotoxins 05-26|Creek phytoplankton 05-26" {
		t.Errorf("%s", joined)
	}
}

func TestAPlanRefuses(t *testing.T) {
	for _, c := range []struct {
		areas    []string
		from, to string
		rules    []sampling.Rule
		why      string
	}{
		{[]string{"A"}, "2025-01-02", "2025-01-02", sampling.Rules, "ends before it starts"},
		{[]string{"A"}, "2025-01-01", "2028-01-10", sampling.Rules, "more than 1098 days"},
		{nil, "2025-01-01", "2025-02-01", sampling.Rules, "no areas or no tests"},
		{[]string{"A"}, "2025-01-01", "2025-02-01", nil, "no areas or no tests"},
	} {
		_, _, err := sampling.Plan(c.areas, day(c.from), day(c.to), c.rules, everyDay)
		if err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%v, wanted %q", err, c.why)
		}
	}
}

// Only whole periods are judged, on the grid a plan from the first day would use.
func TestWholePeriods(t *testing.T) {
	r := sampling.Rules[2]
	if got := periods(r.Whole(day("2025-01-01"), day("2025-03-01"))); got !=
		"01-13..01-26 fortnightly 01-27..02-09 fortnightly 02-10..02-23 fortnightly" {
		t.Errorf("%s", got)
	}
	// A plan from the same day runs on the same fortnights.
	plan := r.Periods(day("2025-01-01"), day("2025-03-01"))
	for _, p := range r.Whole(day("2025-01-01"), day("2025-03-01")) {
		if !slices.Contains(plan, p) {
			t.Errorf("%v is not in the plan's periods", p)
		}
	}
	if got := r.Whole(day("2025-01-08"), day("2025-01-12")); len(got) != 0 {
		t.Errorf("%v", got)
	}
}

func TestMissing(t *testing.T) {
	r := sampling.Rules[1] // biotoxins
	days := []time.Time{day("2025-04-02"), day("2025-04-16"), time.Date(2025, 4, 24, 15, 30, 0, 0, time.UTC)}
	got := sampling.Missing(r, "Bay", day("2025-03-01"), day("2025-05-05"), days)
	var out []string
	for _, m := range got {
		out = append(out, m.Area+" "+m.Test+" "+m.Period.From.Format("01-02")+" "+m.Period.Every.String())
	}
	// March went without, and the week of 7 April; a sample in the afternoon counts for
	// its day.
	if strings.Join(out, "|") != "Bay biotoxins 03-01 monthly|Bay biotoxins 04-07 weekly|Bay biotoxins 04-28 weekly" {
		t.Errorf("%s", strings.Join(out, "|"))
	}
	if got := sampling.Missing(r, "Bay", day("2025-04-07"), day("2025-04-14"), nil); len(got) != 1 {
		t.Errorf("%v", got)
	}
}
