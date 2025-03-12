package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const gradingSheet = "../../examples/b24-07-grading.csv"

func TestGradeTheExample(t *testing.T) {
	r := run("grade", gradingSheet, "--species", "pacific")
	code(t, r, cli.OK)
	has(t, r, "grade  count  weight    mean   share", "2      6836   653.7 kg  96 g   30.1%", "dead   723    17.9 kg   25 g   3.2%",
		"22734 Pacific oysters graded from 72 lots, 1827 kg in all.")
	r = run("grade", gradingSheet, "--species", "pacific", "--units", "us", "--batch", "B24-07")
	has(t, r, "3.4 oz", "4029 lb in all.")
}

func TestGradeFindings(t *testing.T) {
	sheet := writeSheet(t, "date,batch,grade,count,kg\n2025-03-14,B1,2,100,7.9\n2025-03-14,B1,1,50,6.0\n"+
		"2025-03-14,B1,jumbo,5,0.9\n2025-03-14,B1,dead,20,0.5\n")
	r := run("grade", sheet, "--species", "pacific")
	code(t, r, cli.Findings)
	has(t, r, "Check: grade 2 averages 79 g, outside its 85 g to 110 g.", "Check: jumbo is not a grade Pacific oyster sells by.",
		"Check: 11.4% of the count was dead, over the 5.0% allowed.")
	if strings.Contains(r.out, "grade 1 averages") {
		t.Error("grade 1 is within its weights")
	}
	r = run("grade", sheet, "--species", "pacific", "--dead", "0.2")
	if strings.Contains(r.out, "was dead") {
		t.Error("20% allowed")
	}
	var doc map[string]any
	r = run("grade", sheet, "--species", "pacific", "--format", "json")
	code(t, r, cli.Findings)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc["count"] != 175.0 || len(doc["findings"].([]any)) != 3 {
		t.Errorf("%v %v", err, doc)
	}
}

func TestGradeRefusals(t *testing.T) {
	refused(t, run("grade", "--species", "pacific"), "give one grading sheet")
	refused(t, run("grade", gradingSheet), "give the --species")
	refused(t, run("grade", gradingSheet, "--species", "whelk"), "--species")
	refused(t, run("grade", gradingSheet, "--species", "pacific", "--dead", "120%"), "--dead")
	refused(t, run("grade", gradingSheet, "--species", "pacific", "--dead", "lots"), "--dead")
	code(t, run("grade", gradingSheet, "--species", "pacific", "--batch", "B99"), cli.Failed)
	code(t, run("grade", "missing.csv", "--species", "pacific"), cli.Failed)
	code(t, run("grade", writeSheet(t, "date\n"), "--species", "pacific"), cli.Failed)
}
