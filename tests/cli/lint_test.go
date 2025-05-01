package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestLintTheExample(t *testing.T) {
	r := run("lint", record)
	code(t, r, cli.OK)
	has(t, r, "Saltings Oysters: no problems in 4 areas and 8 lots.")
	r = run("lint", "--strict", record)
	code(t, r, cli.Findings)
	has(t, r, "lot B23-05    1300 at market size, not graded for 175 days                         advice",
		`area "Bay 3"  1299 bags of oysters on 2025-02-24, over the 1260 its trestles hold  advice`,
		"Check: no problems, but 3 pieces of advice.")
	// Before the run of grading in spring the farm was full; in summer 2024 all was well.
	has(t, run("lint", "--strict", record, "--on", "2024-11-30"), "1415 bags of oysters on 2024-11-30")
	r = run("lint", "--strict", record, "--on", "2024-06-30")
	code(t, r, cli.OK)
	has(t, r, "Saltings Oysters: no problems, and nothing to look at on 2024-06-30.")
}

func TestLintProblems(t *testing.T) {
	p := writeSheet(t, `{"farm": "", "areas": [{"name": "Bay", "class": "A", "trestles": 10, "bags_per_trestle": 6}],
"lots": [{"id": "L1", "species": "whelk", "area": "Bay", "placed": "2024-04-10", "count": 100, "size_mm": 12}]}`)
	r := run("lint", p)
	code(t, r, cli.Findings)
	has(t, r, "farm    the farm has no name", `lot L1  species "whelk" is not one the farm grows`,
		"Check: 2 problems.")
	// Strict advice waits on a record with problems.
	r = run("lint", "--strict", p)
	code(t, r, cli.Findings)
	has(t, r, "Check: 2 problems; strict advice waits until they are put right.")
	var doc struct {
		Problems []struct {
			Where string `json:"where"`
		} `json:"problems"`
		Advice []any `json:"advice"`
	}
	r = run("lint", p, "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Problems) != 2 || doc.Problems[1].Where != "lot L1" ||
		doc.Advice == nil {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestLintRefusals(t *testing.T) {
	refused(t, run("lint"), "give one farm record")
	refused(t, run("lint", record, "--on", "later"), "--on")
	code(t, run("lint", "missing.json"), cli.Failed)
}
