package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

var trestles = []string{"--bag-rate", "40", "--site", tideSite, "--from", "2025-03-01", "--below", "1.4m"}

func TestCrewShedAndTrestles(t *testing.T) {
	r := run(append([]string{"crew", "--people", "4", "--oysters", "120000", "--machine", "15000", "--rate", "3000",
		"--bags", "600"}, trestles...)...)
	code(t, r, cli.OK)
	has(t, r, "grading            12000 an hour     10.0   1.2 shed days",
		"turning bags       160 bags an hour  3.8    Sun 02 Mar 10:46",
		"  on the trestles  Sat 01 Mar 09:08  2.9", "  on the trestles  Sun 02 Mar 09:53  0.9", "A crew of 4.")
	// A longer shed day takes fewer days; skipping short windows leaves the trestle plan as it was.
	has(t, run("crew", "--people", "4", "--oysters", "120000", "--machine", "15000", "--rate", "3000", "--shed-day",
		"10h"), "1.0 shed days")
}

func TestCrewIdle(t *testing.T) {
	r := run("crew", "--people", "10", "--oysters", "120000", "--machine", "15000", "--rate", "3000")
	code(t, r, cli.Findings)
	has(t, r, "Check: the crew stand idle 50% of the time waiting on the grader: a crew of 5 would keep up with it.")
	r = run("crew", "--people", "2", "--oysters", "120000", "--machine", "15000", "--rate", "3000")
	code(t, r, cli.Findings)
	has(t, r, "Check: the grader stands idle 60% of the time: the crew cannot feed it.")
	// A quarter idle is the line.
	code(t, run("crew", "--people", "4", "--oysters", "1000", "--machine", "16000", "--rate", "3000"), cli.OK)
}

func TestCrewTooFewWindows(t *testing.T) {
	r := run(append([]string{"crew", "--people", "2", "--bags", "2000", "--days", "3"}, trestles...)...)
	code(t, r, cli.Findings)
	has(t, r, "turning bags       80 bags an hour   25.0   not in 3 days",
		"Check: the windows in 3 days hold 8.0 h of the 25.0 h the bags need: more hands or more days.")
	// Not going out for under three hours leaves only the first day.
	has(t, run(append([]string{"crew", "--people", "2", "--bags", "2000", "--days", "3", "--least", "2.85h"},
		trestles...)...), "hold 2.9 h of the 25.0 h")
}

func TestCrewJSON(t *testing.T) {
	var doc struct {
		Shed struct {
			Pace  float64 `json:"pace"`
			Bound bool    `json:"machine_bound"`
		} `json:"shed"`
		Trestles struct {
			Hours float64 `json:"hours"`
			Left  float64 `json:"left"`
			Trips []struct {
				From string `json:"from"`
			} `json:"trips"`
		} `json:"trestles"`
	}
	r := run(append([]string{"crew", "--people", "5", "--oysters", "120000", "--machine", "15000", "--rate", "3000",
		"--bags", "600", "--format", "json"}, trestles...)...)
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Shed.Pace != 15000 || !doc.Shed.Bound ||
		doc.Trestles.Hours != 3 || doc.Trestles.Left != 0 || len(doc.Trestles.Trips) != 2 ||
		doc.Trestles.Trips[0].From != "2025-03-01 09:08" {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestCrewRefusals(t *testing.T) {
	refused(t, run("crew"), "--people")
	refused(t, run("crew", "--people", "4"), "give --oysters")
	refused(t, run("crew", "--people", "4", "--oysters", "1000"), "--machine and --rate")
	refused(t, run("crew", "--people", "4", "--oysters", "1000", "--machine", "1", "--rate", "1", "--shed-day", "30h"),
		"at most 24 hours")
	refused(t, run("crew", "--people", "4", "--bags", "60"), "--bag-rate")
	refused(t, run("crew", "--people", "4", "--bags", "60", "--bag-rate", "40"), "--site, --from and --below")
	refused(t, run(append([]string{"crew", "--people", "4", "--bags", "60", "--days", "0"}, trestles...)...), "--days")
	refused(t, run(append([]string{"crew", "--people", "4", "--bags", "60", "--day", "late"}, trestles...)...), "--day")
	refused(t, run(append([]string{"crew", "--people", "4", "--bags", "60", "--least", "soon"}, trestles...)...),
		"--least")
	refused(t, run("crew", "--people", "4", "--bags", "60", "--bag-rate", "40", "--site", tideSite, "--from", "today",
		"--below", "1m"), "--from")
	refused(t, run("crew", "--people", "4", "--bags", "60", "--bag-rate", "40", "--site", tideSite, "--from",
		"2025-03-01", "--below", "low"), "--below")
	code(t, run("crew", "--people", "4", "--bags", "60", "--bag-rate", "40", "--site", "missing.json", "--from",
		"2025-03-01", "--below", "1m"), cli.Failed)
}
