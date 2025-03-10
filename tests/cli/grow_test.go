package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const ukWater = "8,8,9,11,14,17,19,19,17,14,11,9"

func TestGrowToMarket(t *testing.T) {
	r := run("grow", "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01", "--water", ukWater)
	code(t, r, cli.OK)
	has(t, r, "month    water   length  weight  grade", "2026-09  18.0 C  78 mm   80 g    3",
		"Pacific oyster from 12 mm, put out on 2025-04-01.", "It reaches 75 mm on 2026-08-15, after 501 days.")
	// A seed given as a weight, grown to a weight, in US units.
	r = run("grow", "--species", "pacific", "--seed", "2 g", "--start", "2025-04-01", "--water", ukWater, "--to", "130g", "--units", "us")
	code(t, r, cli.Findings)
	has(t, r, "Check: it does not reach 3.66 in in 24 months.", "60.0 F", "0.82 in")
}

func TestGrowJSON(t *testing.T) {
	var doc map[string]any
	r := run("grow", "--species", "mussel", "--seed", "15mm", "--start", "2025-05-01", "--water", ukWater, "--months", "18",
		"--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["species"] != "mussel" || doc["reaches"] == nil || len(doc["months"].([]any)) != 19 || len(doc["findings"].([]any)) != 0 {
		t.Errorf("%v", doc)
	}
}

func TestGrowRefusals(t *testing.T) {
	base := []string{"grow", "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01"}
	refused(t, run("grow"), "give the --species")
	refused(t, run(append(base, "--water", "8,9")...), "twelve monthly temperatures")
	refused(t, run(append(base, "--water", "8,8,9,11,14,17,warm,19,17,14,11,9")...), "month 7")
	refused(t, run(append(base, "--water", "8,8,9,11,14,17,45,19,17,14,11,9")...), "not sea water")
	refused(t, run("grow", "--species", "whelk", "--seed", "1mm", "--start", "2025-01-01", "--water", ukWater), "--species")
	refused(t, run("grow", "--species", "pacific", "--seed", "big", "--start", "2025-01-01", "--water", ukWater), "--seed")
	refused(t, run("grow", "--species", "pacific", "--seed", "-1mm", "--start", "2025-01-01", "--water", ukWater), "--seed")
	refused(t, run("grow", "--species", "pacific", "--seed", "12mm", "--start", "April", "--water", ukWater), "--start")
	refused(t, run(append(base, "--water", ukWater, "--months", "0")...), "--months")
	refused(t, run(append(base, "--water", ukWater, "--to", "x")...), "--to")
	refused(t, run(append(base, "--water", ukWater, "--seed", "170mm")...), "under 160")
	refused(t, run(append(base, "--water", ukWater, "extra")...), "takes no file")
}
