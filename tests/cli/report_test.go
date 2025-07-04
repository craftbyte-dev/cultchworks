package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestReport(t *testing.T) {
	r := run("report", record, "--log", seaLog, "--on", "2025-01-31")
	code(t, r, cli.OK)
	has(t, r, "# Saltings Oysters\n\nThe farm on 2025-01-31.\n", "## Stock\n",
		"| B23-05 | pacific | Bay 3 | 1300 | 78 mm | 85% | 77% |", "| M24-03 | mussel | Longline 1 | 127600 | 46 mm | 28% | 73% |",
		"## Harvests\n", "| 2025-01 | 110000 | 2.07 t |", "In all 198000, 8.88 t.",
		"## Worth a look\n\n- lot B23-05: 1300 at market size, not graded for 151 days\n",
		"## The year ahead\n", "| Jul 2025 | 2 | 125975 | 8.98 t |")
	// The sections come in order.
	last := -1
	for _, h := range []string{"## Stock", "## Harvests", "## Worth a look", "## The year ahead"} {
		i := strings.Index(r.out, h)
		if i < last {
			t.Errorf("%s is out of order", h)
		}
		last = i
	}
}

func TestReportWithoutTheForecast(t *testing.T) {
	r := run("report", record, "--on", "2024-06-30", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "Nothing harvested yet.", "## Worth a look\n\nNothing.\n", "| B24-04 | pacific | Bay 3 | 120000 | 0.47 in |")
	if strings.Contains(r.out, "The year ahead") {
		t.Error("a forecast with no water")
	}
	has(t, run("report", record, "--on", "2023-01-01"), "No stock alive.")
	// The year's water too cold for anything to reach market.
	has(t, run("report", record, "--on", "2024-04-15", "--water", "2,2,2,2,2,2,2,2,2,2,2,2"),
		"No lot reaches market length in the year.")
}

func TestReportToAFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "season.md")
	r := run("report", record, "--out", p)
	code(t, r, cli.OK)
	if r.out != "Wrote "+p+".\n" {
		t.Errorf("%q", r.out)
	}
	data, err := os.ReadFile(p)
	if err != nil || !strings.HasPrefix(string(data), "# Saltings Oysters\n") {
		t.Errorf("%v %q", err, data)
	}
	code(t, run("report", record, "--out", filepath.Join(p, "no", "such")), cli.Failed)
}

func TestReportRefusals(t *testing.T) {
	refused(t, run("report"), "give one farm record")
	refused(t, run("report", record, "--units", "imperialist"), "--units")
	refused(t, run("report", record, "--on", "soon"), "--on")
	refused(t, run("report", record, "--water", "1,2"), "twelve")
	code(t, run("report", "missing.json"), cli.Failed)
	bad := writeSheet(t, `{"farm": "", "areas": [], "lots": []}`)
	r := run("report", bad)
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "1 problem; lint it") {
		t.Errorf("%s", r.err)
	}
}

func TestReportWithCosts(t *testing.T) {
	r := run("report", record, "--prices", costs, "--on", "2025-01-31")
	code(t, r, cli.OK)
	has(t, r, "## Costs\n\n| lot | seed | bags and labour | grading | purifying | total | a dozen |\n",
		"| B23-05 | £1305.00 | £8075.64 | £577.68 | £1883.00 | £11841.32 | £2.05 |",
		"| M24-03 | £270.00 | £0.00 | £669.60 | £259.00 | £1198.60 | £0.07 |",
		"In all £37337.03, of which £22308.56 on 1422.3 bag-years.\n")
	// The section agrees with the cost command, lot by lot.
	c := run("cost", record, "--prices", costs, "--on", "2025-01-31", "--format", "csv")
	code(t, c, cli.OK)
	for _, line := range strings.Split(strings.TrimSpace(c.out), "\n")[1:] {
		f := strings.Split(line, ",")
		if !strings.Contains(r.out, "| "+f[0]+" | "+strings.Join(f[2:], " | ")+" |") {
			t.Errorf("no row for %s", line)
		}
	}
	if i, j := strings.Index(r.out, "## Worth a look"), strings.Index(r.out, "## Costs"); j < i {
		t.Error("the costs come before the advice")
	}
	if strings.Contains(run("report", record).out, "## Costs") {
		t.Error("costs with no prices")
	}
	has(t, run("report", record, "--prices", costs, "--on", "2023-01-01"), "## Costs\n\nNothing placed yet.\n")
}

func TestReportCostRefusals(t *testing.T) {
	code(t, run("report", record, "--prices", "missing.json"), cli.Failed)
	p := writeSheet(t, `{"currency": "£", "bag_years": 5, "seed_per_thousand": {"pacific": 1}}`)
	r := run("report", record, "--prices", p, "--on", "2025-01-31")
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, p+": ") || !strings.Contains(r.err, "no seed price for native oyster") {
		t.Errorf("%s", r.err)
	}
}

func TestReportWithSampling(t *testing.T) {
	r := run("report", record, "--on", "2025-01-31", "--prices", costs, "--log", seaLog,
		"--ecoli", ecoliResults, "--toxins", toxinResults, "--counts", phytoCounts)
	code(t, r, cli.OK)
	has(t, r, "## Sampling\n\nChecked E. coli from 2024-02-01 up to 2025-02-01, biotoxins from 2024-02-01 up to 2025-02-01 "+
		"and phytoplankton from 2024-02-01 up to 2025-02-01.\n",
		"| Bay 3 | E. coli | 12 | 100% | 0 |", "| Creek | phytoplankton | 41 | 93% | 3 |",
		"| Longline 1 | biotoxins | 36 | 0% | 36 |",
		"- No sample from Longline 1 for E. coli, biotoxins and phytoplankton in any period.\n"+
			"- No sample from Bay 3, Creek and Outfall for biotoxins in the month from 2024-02-01 to 2024-02-29.\n",
		"- No sample from Creek for phytoplankton in the fortnight from 2024-12-30 to 2025-01-12.\n")
	if n := strings.Count(r.out, "\n- No sample"); n != 5 {
		t.Errorf("%d gaps", n)
	}
	last := -1
	for _, h := range []string{"## Worth a look", "## Costs", "## Sampling", "## The year ahead"} {
		i := strings.Index(r.out, h)
		if i < last {
			t.Errorf("%s is out of order", h)
		}
		last = i
	}
	if strings.Contains(run("report", record, "--on", "2025-01-31").out, "## Sampling") {
		t.Error("sampling with no results")
	}
}

func TestReportSamplingOnlyWhatIsGiven(t *testing.T) {
	r := run("report", record, "--on", "2021-06-01", "--ecoli", ecoliResults, "--toxins", toxinResults)
	code(t, r, cli.OK)
	has(t, r, "Checked E. coli from 2020-06-02 up to 2021-06-02 and biotoxins from 2020-06-02 up to 2021-06-02.\n",
		"- No sample from Bay 3, Creek, Outfall and Longline 1 for E. coli and biotoxins in any period.\n\n")
	if strings.Contains(r.out, "phytoplankton") {
		t.Error("algae checked with no counts")
	}
	// Every period of a test sampled in every area.
	sheet := "date,area,ecoli\n"
	for m := 2; m <= 13; m++ {
		for _, a := range []string{"Bay 3", "Creek", "Outfall", "Longline 1"} {
			sheet += fmt.Sprintf("%s,%s,20\n", time.Date(2023, time.Month(m), 10, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), a)
		}
	}
	r = run("report", record, "--on", "2024-01-31", "--ecoli", writeSheet(t, sheet))
	has(t, r, "| Longline 1 | E. coli | 12 | 100% | 0 |", "Every period sampled.\n")
	// One month short in one area.
	r = run("report", record, "--on", "2024-01-31", "--ecoli", writeSheet(t, strings.Replace(sheet, "2023-07-10,Creek,20\n", "", 1)))
	has(t, r, "| Creek | E. coli | 12 | 92% | 1 |", "- No sample from Creek for E. coli in the month from 2023-07-01 to 2023-07-31.\n")
	code(t, run("report", record, "--ecoli", "missing.csv"), cli.Failed)
	code(t, run("report", record, "--counts", writeSheet(t, "date,area\n")), cli.Failed)
}
