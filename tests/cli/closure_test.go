package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const rain = "../../examples/creek-rain.csv"

func TestClosureTheExample(t *testing.T) {
	r := run("closure", rain, "--harvest", "2025-01-27,2025-02-03")
	code(t, r, cli.Findings)
	has(t, r, "closed from       opens             hours  most rain",
		"2025-01-26 06:00  2025-01-29 03:00  69     31.8 mm to 2025-01-26 09:00",
		"159.8 mm fell in 59 days; the area was closed 22.2% of the time under a rule of 20 mm in 24.0 h, closed 2 days.",
		"Check: the harvest on 2025-01-27 falls in the closure from 2025-01-26 06:00 to 2025-01-29 03:00.")
	if indexOf(r.out, "2025-02-03") >= 0 {
		t.Errorf("an open day was flagged:\n%s", r.out)
	}
	// A plan that only closes for the heaviest rain.
	r = run("closure", rain, "--trigger", "30", "--close", "3d")
	code(t, r, cli.OK)
	has(t, r, "2025-01-26 09:00  2025-01-29 15:00  78")
}

func TestClosureHarvestDayCountsWorkingHours(t *testing.T) {
	// The area opens at 03:00 on the 29th, before the crew are out.
	code(t, run("closure", rain, "--harvest", "2025-01-29"), cli.OK)
	// Opening at 18:00 still loses the day.
	p := writeSheet(t, "time,mm\n2025-03-01 18:00,25\n2025-03-02 00:00,0\n")
	r := run("closure", p, "--close", "24h", "--harvest", "2025-03-02")
	code(t, r, cli.Findings)
	// The midnight reading keeps the rain in its day, and a closure running past the log
	// counts only the logged hours toward the share.
	has(t, r, "the harvest on 2025-03-02 falls in the closure from 2025-03-01 18:00 to 2025-03-03 00:00",
		"25.0 mm fell in 7.0 h; the area was closed 100.0% of the time")
}

func TestClosureJSON(t *testing.T) {
	var doc struct {
		Closures []struct {
			From  string  `json:"from"`
			Hours float64 `json:"hours"`
			Peak  float64 `json:"peak_mm"`
		} `json:"closures"`
		Closed   float64  `json:"closed_hours"`
		Findings []string `json:"findings"`
	}
	r := run("closure", rain, "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Closures) != 5 || doc.Closed != 314 ||
		doc.Closures[1].Peak != 31.8 || doc.Findings == nil || len(doc.Findings) != 0 {
		t.Errorf("%v %+v\n%s", err, doc, r.out)
	}
}

func TestClosureRefusals(t *testing.T) {
	refused(t, run("closure"), "give one rain log")
	refused(t, run("closure", rain, "--trigger", "0"), "--trigger")
	refused(t, run("closure", rain, "--trigger", "NaN"), "--trigger")
	refused(t, run("closure", rain, "--within", "0h"), "--within")
	refused(t, run("closure", rain, "--close", "a while"), "--close")
	refused(t, run("closure", rain, "--close", "100d"), "--close")
	refused(t, run("closure", rain, "--harvest", "2025-01-27,later"), "--harvest")
	code(t, run("closure", "missing.csv"), cli.Failed)
	r := run("closure", writeSheet(t, "time,mm\n2025-01-01 00:00,x\n"))
	code(t, r, cli.Failed)
}
