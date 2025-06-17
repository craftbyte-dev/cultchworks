package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const creekLog = "../../examples/creek-temps.csv"

func TestCompareTwoSites(t *testing.T) {
	r := run("compare", seaLog, creekLog, "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01")
	code(t, r, cli.OK)
	has(t, r,
		"  site         mean    coldest  warmest  degree days  reaches size  days  ripe by",
		// The creek's warmer summer beats its colder winter.
		"  creek-temps  13.4 C  4.3 C    22.4 C   2114         2026-07-15    470   Jul 15",
		"  bay3-temps   13.6 C  7.0 C    20.0 C   2019         2026-07-19    474   Jul 24",
		"Pacific oyster from 12 mm, put out on 2025-04-01 and grown in each site's logged water to 75 mm.",
		"creek-temps gets there 4 days sooner than bay3-temps.")
}

// The creek's log is in Fahrenheit, and reads the same as if it were in C.
func TestCompareInUSUnits(t *testing.T) {
	r := run("compare", seaLog, creekLog, "--species", "native", "--seed", "10mm", "--start", "2025-04-01", "--months", "12",
		"--names", "Bay 3,Creek", "--units", "us")
	code(t, r, cli.Findings)
	has(t, r,
		"  Bay 3  56.4 F  44.6 F   68.0 F   4927         not in 12 months        Jul 6",
		"Native oyster from 0.39 in, put out on 2025-04-01 and grown in each site's logged water to 2.76 in.",
		"Degree days are above the 43 F it starts growing at",
		"Check: at Bay 3 it does not reach 2.76 in in 12 months.",
		"Check: at Creek it does not reach 2.76 in in 12 months.")
	if strings.Contains(r.out, "sooner") {
		t.Errorf("%s", r.out)
	}
}

func TestCompareJSON(t *testing.T) {
	r := run("compare", creekLog, seaLog, "--species", "mussel", "--seed", "15mm", "--start", "2025-03-01", "--format", "json")
	code(t, r, cli.OK)
	var doc struct {
		Species string
		Sites   []map[string]any
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Sites) != 2 || doc.Species != "mussel" {
		t.Fatalf("%+v", doc)
	}
	// Ranked by the day each reaches size, the first no later than the second.
	a, b := doc.Sites[0]["reaches"].(string), doc.Sites[1]["reaches"].(string)
	if a > b || doc.Sites[0]["days"].(float64) > doc.Sites[1]["days"].(float64) {
		t.Errorf("%v", doc.Sites)
	}
}

// The same log twice, under two names, comes out level.
func TestCompareASiteWithItself(t *testing.T) {
	r := run("compare", seaLog, seaLog, "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01", "--names", "A,B")
	code(t, r, cli.OK)
	has(t, r, "A and B get there on the same day.")
}

func TestCompareRefuses(t *testing.T) {
	base := []string{"--species", "pacific", "--seed", "12mm", "--start", "2025-04-01"}
	for _, c := range []struct {
		args []string
		why  string
	}{
		{append([]string{seaLog}, base...), "give two or more temperature logs"},
		{[]string{seaLog, creekLog, "--seed", "12mm", "--start", "2025-04-01"}, "give two or more"},
		{append([]string{seaLog, creekLog, "--months", "0"}, base...), "--months"},
		{append([]string{seaLog, creekLog, "--to", "10mm"}, base...), "--to: grow it to more than the 12 mm"},
		{append([]string{seaLog, creekLog, "--names", "A"}, base...), "--names: 1 name for 2 logs"},
		{append([]string{seaLog, creekLog, "--names", "A,A"}, base...), "--names: give each site a name once"},
		{append([]string{seaLog, creekLog}, "--species", "pacific", "--seed", "12mm", "--start", "April"), "--start"},
	} {
		refused(t, run(append([]string{"compare"}, c.args...)...), c.why)
	}
	code(t, run(append([]string{"compare", seaLog, "missing.csv"}, base...)...), cli.Failed)
}
