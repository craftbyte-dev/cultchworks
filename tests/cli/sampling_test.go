package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestSamplingTheRecordsAreasOnTheTide(t *testing.T) {
	r := run("sampling", "--record", record, "--from", "2025-04-01", "--to", "2025-05-01", "--site", tideSite, "--below", "1.6m")
	code(t, r, cli.Findings)
	has(t, r,
		"  day         area        samples                            low water",
		"  Tue 01 Apr  Bay 3       E. coli, biotoxins, phytoplankton  10:20 to 13:15",
		"  Tue 01 Apr  Longline 1  E. coli, biotoxins, phytoplankton  10:20 to 13:15",
		"  Mon 14 Apr  Outfall     biotoxins, phytoplankton           09:11 to 11:02",
		"  Mon 28 Apr  Creek       biotoxins, phytoplankton           08:55 to 11:35",
		"36 samples on 4 days to 4 areas (Bay 3, Creek, Outfall, Longline 1) from 2025-04-01 up to 2025-05-01.",
		"Each on a day with 1.0 h under 1.60 m at Bay 3 trestles between 06:00 and 18:00.",
		// The neap week has no daytime low water under the level.
		"Check: no day fit to sample Bay 3, Creek, Outfall and Longline 1 for biotoxins and phytoplankton in the week from 2025-04-07 to 2025-04-13.")
	// Out of the bloom season the algae are fortnightly, the rest monthly.
	r = run("sampling", "--areas", "Bay 3, Creek", "--from", "2025-01-01", "--to", "2025-03-01")
	code(t, r, cli.OK)
	has(t, r, "  Wed 01 Jan  Bay 3  E. coli, biotoxins, phytoplankton", "  Mon 13 Jan  Creek  phytoplankton",
		"  Mon 10 Feb  Creek  E. coli, biotoxins, phytoplankton", "18 samples on 5 days to 2 areas (Bay 3, Creek)")
}

// A plan starting on a Saturday takes its first week's samples on the Monday, unless the
// weekends are worked.
func TestSamplingOnWeekends(t *testing.T) {
	r := run("sampling", "--areas", "Bay 3", "--from", "2025-04-05", "--to", "2025-04-21")
	code(t, r, cli.OK)
	has(t, r, "  Mon 07 Apr  Bay 3  E. coli, biotoxins, phytoplankton\n  Mon 14 Apr  Bay 3  biotoxins, phytoplankton\n")
	r = run("sampling", "--areas", "Bay 3", "--from", "2025-04-05", "--to", "2025-04-21", "--weekends")
	code(t, r, cli.OK)
	has(t, r, "  Sat 05 Apr  Bay 3  E. coli, biotoxins, phytoplankton\n  Mon 14 Apr  Bay 3  biotoxins, phytoplankton\n")
}

func TestSamplingJSON(t *testing.T) {
	r := run("sampling", "--record", record, "--from", "2025-04-01", "--to", "2025-05-01", "--site", tideSite, "--below", "1.6m",
		"--format", "json")
	code(t, r, cli.Findings)
	var doc struct {
		Samples int
		Visits  []struct {
			Day, Area string
			Tests     []string
			LowWater  map[string]string `json:"low_water"`
		}
		Findings []string
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Samples != 36 || len(doc.Visits) != 16 || len(doc.Findings) != 1 {
		t.Fatalf("%+v", doc)
	}
	if v := doc.Visits[15]; v.Day != "2025-04-28" || v.Area != "Longline 1" || v.LowWater["from"] != "08:55" || len(v.Tests) != 2 {
		t.Errorf("%+v", v)
	}
	r = run("sampling", "--areas", "A", "--from", "2025-07-01", "--to", "2025-07-08", "--format", "json")
	code(t, r, cli.OK)
	has(t, r, `"findings": []`, `"samples": 5`, `"day": "2025-07-07"`)
}

func TestSamplingRefuses(t *testing.T) {
	for _, c := range []struct {
		args []string
		why  string
	}{
		{[]string{"--from", "2025-04-01", "--to", "2025-05-01"}, "give the --areas or a --record"},
		{[]string{"--areas", "A", "--record", record, "--from", "2025-04-01", "--to", "2025-05-01"}, "one of them"},
		{[]string{"--areas", "A", "--from", "2025-04-01"}, "give the days the plan runs"},
		{[]string{"--areas", "A", "--from", "2025-04-01", "--to", "2025-04-01"}, "plan from 1 to 1098 days"},
		{[]string{"--areas", "A,,B", "--from", "2025-04-01", "--to", "2025-05-01"}, `"" is empty or given twice`},
		{[]string{"--areas", "A,A", "--from", "2025-04-01", "--to", "2025-05-01"}, `"A" is empty or given twice`},
		{[]string{"--areas", "A", "--from", "2025-04-01", "--to", "2025-05-01", "--site", tideSite}, "--site needs the level"},
		{[]string{"--areas", "A", "--from", "2025-04-01", "--to", "2025-05-01", "--below", "1m"}, "--below needs a tide --site"},
		{[]string{"--areas", "A", "--from", "2025-04-01", "--to", "2025-05-01", "--site", tideSite, "--below", "1"}, "--below"},
		{[]string{"--areas", "A", "--from", "2025-04-01", "--to", "2025-05-01", "--site", tideSite, "--below", "1m", "--least", "0h"}, "--least"},
		{[]string{"--areas", "A", "--from", "2025-04-01", "--to", "2025-05-01", "--site", tideSite, "--below", "1m", "--day", "18:00-06:00"}, "--day"},
	} {
		refused(t, run(append([]string{"sampling"}, c.args...)...), c.why)
	}
	code(t, run("sampling", "--areas", "A", "--from", "2025-04-01", "--to", "2025-05-01", "--site", "missing.json", "--below", "1m"), cli.Failed)
}
