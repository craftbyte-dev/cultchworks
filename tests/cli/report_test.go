package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
