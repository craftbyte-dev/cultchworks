package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const phytoCounts = "../../examples/phyto-counts.csv"

func TestBloomTheExample(t *testing.T) {
	r := run("bloom", phytoCounts, "--toxins", toxinResults)
	code(t, r, cli.OK)
	has(t, r, "area     genus             over from   to          samples  most cells/L  tested      toxin shut",
		"Bay 3    Dinophysis        2024-04-15  2024-04-15  1        180           2024-04-15  no",
		"Creek    Alexandrium       2024-04-23  2024-05-14  4        1800          2024-04-23  2024-05-07, 14 days later",
		"Outfall  Pseudo-nitzschia  2025-01-22  2025-02-19  5        1044000       2025-01-22  2025-02-12, 21 days later",
		"4 runs of a genus over its trigger to 2025-02-26.",
		"3 of them went on to shut the area for their toxin within 28 days.")
	// A shorter warning lets the slower blooms go unconnected.
	has(t, run("bloom", phytoCounts, "--toxins", toxinResults, "--warn", "20d"),
		"1 of them went on to shut the area for their toxin within 20 days.")
	// Without the flesh results there is nothing to say about tests.
	r = run("bloom", phytoCounts)
	code(t, r, cli.OK)
	if indexOf(r.out, "tested") >= 0 {
		t.Errorf("%s", r.out)
	}
}

func TestBloomStillRunning(t *testing.T) {
	r := run("bloom", phytoCounts, "--on", "2025-02-12")
	code(t, r, cli.Findings)
	has(t, r, "Outfall  Pseudo-nitzschia  2025-01-22  still over",
		"Check: Pseudo-nitzschia is over its trigger at Outfall, 1044000 cells a litre on 2025-02-12: test the flesh for ASP.")
	has(t, run("bloom", phytoCounts, "--on", "2024-03-10"), "No count passed its trigger to 2024-03-10.")
}

func TestBloomUntested(t *testing.T) {
	counts := writeSheet(t, "date,area,genus,cells\n2024-06-03,Creek,Dinophysis,300\n2024-06-24,Creek,Dinophysis,20\n")
	flesh := writeSheet(t, "date,area,toxin,result\n2024-06-03,Creek,PSP,<LOD\n2024-06-12,Creek,DSP,40\n")
	r := run("bloom", counts, "--toxins", flesh)
	code(t, r, cli.Findings)
	has(t, r, "Check: Dinophysis passed its trigger at Creek on 2024-06-03 and no DSP test followed within 7 days.")
	code(t, run("bloom", counts, "--toxins", flesh, "--test-within", "9d"), cli.OK)
	// Too soon to say: the week has not run out on the report day.
	code(t, run("bloom", counts, "--toxins", flesh, "--on", "2024-06-08"), cli.Findings)
	r = run("bloom", counts, "--toxins", flesh, "--on", "2024-06-08")
	if indexOf(r.out, "no DSP test") >= 0 {
		t.Errorf("%s", r.out)
	}
}

func TestBloomJSON(t *testing.T) {
	var doc struct {
		Episodes []struct {
			Genus   string   `json:"genus"`
			Toxin   string   `json:"toxin"`
			Cells   float64  `json:"most_cells"`
			Shut    string   `json:"shut"`
			Lead    *float64 `json:"lead_days"`
			Running bool     `json:"running"`
		} `json:"episodes"`
	}
	r := run("bloom", phytoCounts, "--toxins", toxinResults, "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Episodes) != 4 || doc.Episodes[0].Lead != nil ||
		doc.Episodes[0].Shut != "" || doc.Episodes[2].Lead == nil || *doc.Episodes[2].Lead != 21 ||
		doc.Episodes[3].Toxin != "ASP" || doc.Episodes[3].Cells != 1044000 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestBloomRefusals(t *testing.T) {
	refused(t, run("bloom"), "give one counts file")
	refused(t, run("bloom", phytoCounts, "--test-within", "0d"), "--test-within")
	refused(t, run("bloom", phytoCounts, "--warn", "soon"), "--warn")
	refused(t, run("bloom", phytoCounts, "--apart", "1y"), "--apart")
	refused(t, run("bloom", phytoCounts, "--on", "May"), "--on")
	code(t, run("bloom", phytoCounts, "--on", "2023-01-01"), cli.Failed)
	code(t, run("bloom", "missing.csv"), cli.Failed)
	code(t, run("bloom", phytoCounts, "--toxins", "missing.csv"), cli.Failed)
}
