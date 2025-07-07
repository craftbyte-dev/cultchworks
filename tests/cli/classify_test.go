package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const results = "../../examples/ecoli-results.csv"

func TestClassifyTheExample(t *testing.T) {
	r := run("classify", results, "--on", "2025-02-28")
	code(t, r, cli.Findings)
	has(t, r, "area     class  results  under 230  under 4600  worst", "Bay 3    A      36       94%        100%        400 on 2024-02-11",
		"Outfall  C      36       8%         83%         44000 on 2022-06-09",
		"Classed on the 3 years of results to 2025-02-28; E. coli in MPN a 100 g.",
		"Check: Outfall is class C: relaid for two months in class A or B water.")
	// A year of results is too few to class on.
	r = run("classify", results, "--years", "1")
	code(t, r, cli.Findings)
	has(t, r, "Check: Bay 3 has 13 results, under the 24 a class needs.", "Classed on the 1 year of results to 2025-02-07")
}

func TestClassifyJSON(t *testing.T) {
	var doc struct {
		Areas []struct {
			Area  string `json:"area"`
			Class string `json:"class"`
		} `json:"areas"`
		Findings []string `json:"findings"`
	}
	r := run("classify", results, "--format", "json", "--on", "2025-02-28")
	code(t, r, cli.Findings)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Areas) != 3 || doc.Areas[1].Class != "B" ||
		len(doc.Findings) != 1 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestClassifyRefusals(t *testing.T) {
	refused(t, run("classify"), "give one results file")
	refused(t, run("classify", results, "--years", "0"), "--years")
	refused(t, run("classify", results, "--least", "0"), "--least")
	refused(t, run("classify", results, "--on", "soon"), "--on")
	code(t, run("classify", results, "--on", "2019-01-01"), cli.Failed)
	code(t, run("classify", "missing.csv"), cli.Failed)
}

func TestClassHistory(t *testing.T) {
	r := run("classify", results, "--since", "2022-01-01", "--on", "2025-02-28")
	code(t, r, cli.Findings)
	has(t, r, "  Bay 3    B      2022-01  2022-03  3\n  Bay 3    A      2022-04  2025-02  35\n",
		"  Creek    B      2022-01  2025-02  38\n", "  Outfall  C      2022-06  2023-11  18\n",
		"Classed at each month's end from 2022-01 and on 2025-02-28, each on the 3 years of results before it.\n",
		"Check: Outfall fell from class B to C by 2022-02-28.\nCheck: Outfall fell from class B to C by 2022-06-30.\n"+
			"Check: Outfall fell from class B to C by 2024-01-31.\n")
	// Bay 3 rose from B to A: a rise is not a finding.
	if strings.Contains(r.out, "Bay 3 fell") || strings.Count(r.out, "Check:") != 3 {
		t.Errorf("%s", r.out)
	}
	// Each month end's class is the one classify gives on that day.
	for d, want := range map[string]string{"2022-01-31": "B", "2022-02-28": "C", "2023-12-31": "B", "2024-01-31": "C"} {
		has(t, run("classify", results, "--on", d, "--format", "csv"), "Outfall,"+want+",")
	}
}

func TestClassHistoryEndsOnTheDay(t *testing.T) {
	r := run("classify", results, "--since", "2023-11-10", "--on", "2024-01-15", "--format", "json")
	code(t, r, cli.Findings)
	var doc struct {
		Spells []struct {
			Area, Class, From, To string
			Months                int
		}
		Findings []string
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	last := doc.Spells[len(doc.Spells)-1]
	if len(doc.Spells) != 5 || last.Area != "Outfall" || last.Class != "C" || last.From != "2024-01-15" || last.To != "2024-01-15" {
		t.Errorf("%+v", doc.Spells)
	}
	if len(doc.Findings) != 1 || doc.Findings[0] != "Outfall fell from class B to C by 2024-01-15" {
		t.Errorf("%v", doc.Findings)
	}
	// With no fall the history exits clean.
	code(t, run("classify", results, "--since", "2024-02-01", "--on", "2025-02-28"), cli.OK)
}

func TestClassHistoryRefuses(t *testing.T) {
	refused(t, run("classify", results, "--since", "2025-03-01", "--on", "2025-02-28"), "--since: give a day before 2025-02-28")
	refused(t, run("classify", results, "--since", "2000-01-01", "--on", "2025-02-28"), "--since: class on at most 240")
	refused(t, run("classify", results, "--since", "lately"), "--since")
	r := run("classify", results, "--since", "2010-01-01", "--on", "2012-01-01")
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "no result in the 3 years before any month end from 2010-01-01 to 2012-01-01") {
		t.Errorf("%s", r.err)
	}
}
