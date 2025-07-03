package cli_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const ecoliResults = "../../examples/ecoli-results.csv"

func TestMonitoringTheExamples(t *testing.T) {
	r := run("monitoring", "--ecoli", ecoliResults, "--toxins", toxinResults, "--counts", phytoCounts)
	code(t, r, cli.Findings)
	has(t, r,
		"  area     test           periods  sampled  missing",
		"  Creek    E. coli        35       100%     0",
		"  Creek    phytoplankton  41       98%      1",
		"  Outfall  biotoxins      34       100%     0",
		// Each test over its own files' days, the E. coli at most three years back.
		"Checked E. coli from 2022-02-08 up to 2025-02-08, biotoxins from 2024-03-04 up to 2025-02-27 and "+
			"phytoplankton from 2024-03-04 up to 2025-02-27.",
		// The Creek went five weeks without a count over the new year.
		"Check: no sample from Creek for phytoplankton in the fortnight from 2024-12-23 to 2025-01-05.")
	if strings.Count(r.out, "Check:") != 1 {
		t.Errorf("%s", r.out)
	}
}

// Taking out one week's toxin samples from the Bay is found, and nothing else is.
func TestMonitoringFindsAGap(t *testing.T) {
	data, err := os.ReadFile(toxinResults)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	dropped := 0
	for _, line := range strings.Split(string(data), "\n") {
		if day, _, _ := strings.Cut(line, ","); day >= "2024-06-10" && day <= "2024-06-16" && strings.Contains(line, ",Bay 3,") {
			dropped++
			continue
		}
		kept = append(kept, line)
	}
	if dropped == 0 {
		t.Fatal("the planted gap took nothing out")
	}
	p := writeSheet(t, strings.Join(kept, "\n"))
	r := run("monitoring", "--toxins", p, "--from", "2024-04-01", "--to", "2024-10-01")
	code(t, r, cli.Findings)
	has(t, r, "  Bay 3    biotoxins  26       96%      1",
		"Check: no sample from Bay 3 for biotoxins in the week from 2024-06-10 to 2024-06-16.")
	if strings.Count(r.out, "Check:") != 1 {
		t.Errorf("%s", r.out)
	}
}

func TestMonitoringAnAreaNeverSampled(t *testing.T) {
	r := run("monitoring", "--ecoli", ecoliResults, "--areas", "Bay 3,Pool", "--from", "2024-01-01", "--to", "2024-04-01",
		"--format", "json")
	code(t, r, cli.Findings)
	var doc struct {
		Checked  []string
		Areas    []map[string]any
		Findings []string
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Areas) != 2 || doc.Areas[1]["area"] != "Pool" || doc.Areas[1]["missing"] != 3.0 || doc.Areas[0]["missing"] != 0.0 {
		t.Errorf("%v", doc.Areas)
	}
	// An area never sampled is one finding, not one for each period.
	if len(doc.Findings) != 1 || doc.Findings[0] != "no sample from Pool for E. coli in any period" {
		t.Errorf("%v", doc.Findings)
	}
	if len(doc.Checked) != 1 || doc.Checked[0] != "E. coli from 2024-01-01 up to 2024-04-01" {
		t.Errorf("%v", doc.Checked)
	}
}

// Two areas that went without different tests in one month are two findings: neither is
// said to have gone without a test it had.
func TestMonitoringNamesOnlyWhatWasMissed(t *testing.T) {
	ecoli := writeSheet(t, "date,area,ecoli\n2024-02-10,North,20\n2024-03-10,North,20\n2024-03-10,South,20\n")
	toxins := writeSheet(t, "date,area,toxin,result\n2024-03-11,North,PSP,<LOD\n2024-03-11,South,PSP,<LOD\n")
	r := run("monitoring", "--ecoli", ecoli, "--toxins", toxins, "--from", "2024-02-01", "--to", "2024-04-01")
	code(t, r, cli.Findings)
	has(t, r, "Check: no sample from North for biotoxins in the month from 2024-02-01 to 2024-02-29.\n",
		"Check: no sample from South for E. coli and biotoxins in the month from 2024-02-01 to 2024-02-29.\n")
	if n := strings.Count(r.out, "Check:"); n != 2 {
		t.Errorf("%d findings\n%s", n, r.out)
	}
	// Areas that went without the same tests still share a line.
	ecoli = writeSheet(t, "date,area,ecoli\n2024-02-10,North,20\n2024-02-10,South,20\n2024-03-10,North,20\n2024-03-10,South,20\n")
	r = run("monitoring", "--ecoli", ecoli, "--toxins", toxins, "--from", "2024-02-01", "--to", "2024-04-01")
	code(t, r, cli.Findings)
	has(t, r, "Check: no sample from North and South for biotoxins in the month from 2024-02-01 to 2024-02-29.\n")
	if n := strings.Count(r.out, "Check:"); n != 1 {
		t.Errorf("%d findings\n%s", n, r.out)
	}
}

func TestMonitoringRefuses(t *testing.T) {
	for _, c := range []struct {
		args []string
		why  string
	}{
		{nil, "give at least one of --ecoli, --toxins and --counts"},
		{[]string{"--ecoli", ecoliResults, "--from", "2024-02-01", "--to", "2024-01-01"}, "check from 1 to 1098 days"},
		{[]string{"--ecoli", ecoliResults, "--from", "2026-01-01"}, "leave no days of E. coli to check"},
		{[]string{"--ecoli", ecoliResults, "--from", "2020-01-01"}, "check at most 1098 days of E. coli"},
		{[]string{"--ecoli", ecoliResults, "--areas", "A,A"}, `"A" is empty or given twice`},
		{[]string{"--ecoli", ecoliResults, "--to", "2025-13-01"}, "--to"},
	} {
		refused(t, run(append([]string{"monitoring"}, c.args...)...), c.why)
	}
	code(t, run("monitoring", "--counts", "missing.csv"), cli.Failed)
	r := run("monitoring", "--ecoli", writeSheet(t, "date,area,ecoli\n"))
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "a heading but no results") {
		t.Errorf("%q", r.err)
	}
	r = run("monitoring", "--toxins", writeSheet(t, "date,area,toxin,result\n2025-01-01,A,XYZ,1\n"))
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "line 2") {
		t.Errorf("%q", r.err)
	}
}
