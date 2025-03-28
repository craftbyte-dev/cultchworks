package cli_test

import (
	"encoding/json"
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
