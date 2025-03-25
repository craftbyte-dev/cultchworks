package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestWindowsOverSpringsAndNeaps(t *testing.T) {
	r := run("windows", tideSite, "--from", "2025-03-01", "--days", "7", "--below", "1.4m", "--least", "2h")
	code(t, r, cli.Findings)
	has(t, r, "day         from   to     hours  lowest", "Sat 01 Mar  09:08  12:00  2.9    0.84 m",
		"9.7 h of work with the water under 1.40 m at Bay 3 trestles, 06:00 to 18:00.",
		"Check: Tue 04 Mar has no window of 2.0 h.", "Check: Fri 07 Mar has no window of 2.0 h.")
	// Working into the evening and asking for less, the first days are clear.
	r = run("windows", tideSite, "--from", "2025-03-01", "--days", "3", "--below", "1.4m", "--least", "1h", "--day", "05:00-21:00")
	code(t, r, cli.OK)
	has(t, r, "Mon 03 Mar  10:44  13:09", "8.0 h of work", "05:00 to 21:00.")
	r = run("windows", tideSite, "--from", "2025-03-01", "--days", "1", "--below", "4.6ft", "--units", "us")
	has(t, r, "2.8 ft", "under 4.6 ft")
}

func TestWindowsJSON(t *testing.T) {
	var doc struct {
		Windows []struct {
			From  string  `json:"from"`
			Hours float64 `json:"hours"`
		} `json:"windows"`
		Findings []string `json:"findings"`
	}
	r := run("windows", tideSite, "--from", "2025-03-01", "--days", "2", "--below", "1.4m", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Windows) != 2 || doc.Windows[0].From != "2025-03-01 09:08" ||
		len(doc.Findings) != 0 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestWindowsRefusals(t *testing.T) {
	refused(t, run("windows", "--from", "2025-03-01", "--below", "1m"), "give one site file")
	refused(t, run("windows", tideSite, "--below", "1m"), "give the day")
	refused(t, run("windows", tideSite, "--from", "2025-03-01", "--below", "1"), "--below")
	refused(t, run("windows", tideSite, "--from", "2025-03-01", "--below", "1m", "--day", "18:00-06:00"), "--day")
	refused(t, run("windows", tideSite, "--from", "2025-03-01", "--below", "1m", "--day", "dawn"), "--day")
	refused(t, run("windows", tideSite, "--from", "2025-03-01", "--below", "1m", "--least", "2"), "--least")
	refused(t, run("windows", tideSite, "--from", "2025-03-01", "--below", "1m", "--days", "400"), "--days")
	refused(t, run("windows", tideSite, "--from", "x", "--below", "1m"), "--from")
	code(t, run("windows", "missing.json", "--from", "2025-03-01", "--below", "1m"), cli.Failed)
}
