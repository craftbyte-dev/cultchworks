package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const tankLog = "../../examples/tank-log.csv"

func TestCycleTheExample(t *testing.T) {
	r := run("cycle", tankLog, "--species", "pacific")
	code(t, r, cli.OK)
	has(t, r, "what                         from              to                lasted  detail",
		"breach, clock restarted      2025-04-08 04:45  2025-04-08 06:30  1.8 h   down to 7.2 C",
		"gap in the log, not counted  2025-04-09 10:00  2025-04-09 11:45  1.8 h",
		"The clock last started at 2025-04-08 06:30; a cycle of 42.0 h was done at 2025-04-10 02:15.")
	// Natives purify down to 5 C, so only the gap holds them up.
	r = run("cycle", tankLog, "--species", "native", "--hours", "72")
	code(t, r, cli.OK)
	has(t, r, "a cycle of 3 days was done at 2025-04-10 09:45.")
	if indexOf(r.out, "breach") >= 0 {
		t.Errorf("%s", r.out)
	}
	has(t, run("cycle", tankLog, "--species", "pacific", "--units", "us"), "down to 45.0 F")
}

func TestCycleNotDone(t *testing.T) {
	r := run("cycle", tankLog, "--species", "pacific", "--hours", "60")
	code(t, r, cli.Findings)
	has(t, r, "Check: the log ends at 2025-04-10 11:45 with 2 days 3.5 h of the 2 days 12.0 h counted: the batch is not done.")
	cold := writeSheet(t, "time,temp,salinity\n2025-04-07 08:00,10,31\n2025-04-07 08:15,6,31\n")
	r = run("cycle", cold, "--species", "pacific")
	code(t, r, cli.Findings)
	has(t, r, "breach, clock restarted  2025-04-07 08:15  still out", "Check: the water was still out of bounds when the "+
		"log ended at 2025-04-07 08:15.")
	clean := writeSheet(t, "time,temp,salinity\n2025-04-07 08:00,10,31\n2025-04-07 08:15,10,31\n")
	has(t, run("cycle", clean, "--species", "pacific"), "The water stayed in bounds for Pacific oyster and the log has no gaps.")
	fresh := writeSheet(t, "time,temp,salinity\n2025-04-07 08:00,10,31\n2025-04-07 08:15,22,18\n")
	has(t, run("cycle", fresh, "--species", "pacific"), "up to 22.0 C and salinity down to 18.0")
}

func TestCycleJSON(t *testing.T) {
	var doc struct {
		Started  string  `json:"clock_started"`
		Ready    string  `json:"ready"`
		Counted  float64 `json:"counted"`
		Breaches []struct {
			To      string  `json:"to"`
			Coldest float64 `json:"coldest_c"`
		} `json:"breaches"`
		Gaps []struct {
			From string `json:"from"`
		} `json:"gaps"`
	}
	r := run("cycle", tankLog, "--species", "pacific", "--format", "json", "--units", "us")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Started != "2025-04-08 06:30" ||
		doc.Ready != "2025-04-10 02:15" || doc.Counted != 42 || len(doc.Breaches) != 1 || doc.Breaches[0].Coldest != 7.2 ||
		doc.Breaches[0].To != "2025-04-08 06:30" || len(doc.Gaps) != 1 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestCycleRefusals(t *testing.T) {
	refused(t, run("cycle", "--species", "pacific"), "give one tank log")
	refused(t, run("cycle", tankLog), "give --species")
	refused(t, run("cycle", tankLog, "--species", "whelk"), "--species")
	refused(t, run("cycle", tankLog, "--species", "pacific", "--hours", "24"), "--hours")
	refused(t, run("cycle", tankLog, "--species", "pacific", "--gap", "0h"), "--gap")
	code(t, run("cycle", "missing.csv", "--species", "pacific"), cli.Failed)
	code(t, run("cycle", writeSheet(t, "time,temp\n"), "--species", "pacific"), cli.Failed)
}
