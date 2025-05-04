package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestTraceADocument(t *testing.T) {
	r := run("trace", record, "--lot", "M24-03", "--on", "2025-01-13", "--toxins", toxinResults)
	code(t, r, cli.OK)
	has(t, r, "harvesting area    Longline 1, class A", "lot                M24-03, mussel",
		"quantity           90000, 740 kg, at 46 mm", "before sale        none; sold as caught")
	has(t, run("trace", record, "--lot", "C23-06", "--on", "2025-01-21"), "Creek, class B",
		"purified, or relaid in class A water")
}

func TestTraceInARainClosure(t *testing.T) {
	r := run("trace", record, "--lot", "N23-09", "--on", "2025-01-28", "--rain", rain)
	code(t, r, cli.Findings)
	has(t, r, "Do not send this batch until the checks below are cleared.",
		"Check: rain closed the area from 2025-01-26 06:00 to 2025-01-29 03:00.")
	code(t, run("trace", record, "--lot", "N23-09", "--on", "2025-01-28", "--rain", rain, "--trigger", "40"), cli.OK)
}

func TestTraceFromAShutArea(t *testing.T) {
	p := copyRecord(t)
	code(t, run("record", "place", p, "--lot", "O25-01", "--species", "pacific", "--area", "Outfall", "--on",
		"2025-01-02", "--count", "5000", "--size", "80mm"), cli.OK)
	code(t, run("record", "harvest", p, "--lot", "O25-01", "--on", "2025-02-20", "--count", "2000", "--weight", "170kg"),
		cli.OK)
	r := run("trace", p, "--lot", "O25-01", "--on", "2025-02-20", "--toxins", toxinResults)
	code(t, r, cli.Findings)
	has(t, r, "Check: Outfall is class C: relaid for two months in class A or B water.",
		"Check: Outfall was shut for ASP from 2025-02-12.")
	var doc struct {
		Class    string   `json:"class"`
		Findings []string `json:"findings"`
	}
	r = run("trace", p, "--lot", "O25-01", "--on", "2025-02-20", "--toxins", toxinResults, "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Class != "C" || len(doc.Findings) != 2 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestTraceARecall(t *testing.T) {
	r := run("trace", record, "--area", "Bay 3", "--from", "2024-11-01")
	code(t, r, cli.OK)
	has(t, r, "2024-11-19  B23-05  pacific  26000  2035 kg", "2025-01-28  N23-09  native   6000   282 kg",
		"3 harvests from Bay 3: 50000, 3.73 t.")
	has(t, run("trace", record, "--area", "Bay 3"), "4 harvests from Bay 3: 74000, 5.66 t.")
	has(t, run("trace", record, "--area", "Outfall"), "0 harvests from Outfall: 0, 0.00 t.")
	var doc struct {
		Harvests []struct {
			Lot string `json:"lot"`
		} `json:"harvests"`
	}
	r = run("trace", record, "--area", "Creek", "--to", "2024-12-31", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Harvests) != 1 || doc.Harvests[0].Lot != "C23-06" {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestTraceRefusals(t *testing.T) {
	refused(t, run("trace"), "give one farm record")
	refused(t, run("trace", record), "one of them")
	refused(t, run("trace", record, "--lot", "A", "--area", "Creek"), "one of them")
	refused(t, run("trace", record, "--lot", "A"), "--on")
	refused(t, run("trace", record, "--lot", "A", "--on", "Monday"), "--on")
	refused(t, run("trace", record, "--area", "Sound"), `"Sound" is not in the record`)
	refused(t, run("trace", record, "--area", "Creek", "--from", "x"), "--from")
	refused(t, run("trace", record, "--area", "Creek", "--to", "x"), "--to")
	refused(t, run("trace", record, "--area", "Creek", "--from", "2025-01-01", "--to", "2024-01-01"), "before --from")
	code(t, run("trace", record, "--lot", "B24-07", "--on", "2025-01-13"), cli.Failed)
	code(t, run("trace", record, "--lot", "M24-03", "--on", "2025-01-13", "--toxins", "missing.csv"), cli.Failed)
	code(t, run("trace", record, "--lot", "M24-03", "--on", "2025-01-13", "--rain", "missing.csv"), cli.Failed)
}
