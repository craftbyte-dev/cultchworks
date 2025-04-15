package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const tankProbe = "../../examples/tank-probe.csv"

func TestSalinityBothWays(t *testing.T) {
	r := run("salinity", "--conductivity", "34.02mS/cm", "--temp", "10.2C", "--depth", "0.5m")
	code(t, r, cli.OK)
	has(t, r, "conductivity  temperature  depth   salinity", "34.02 mS/cm   10.2 C       0.50 m  30.70")
	// The same probe reading in microsiemens.
	has(t, run("salinity", "--conductivity", "34020uS/cm", "--temp", "10.2C", "--depth", "0.5m"), "30.70")
	r = run("salinity", "--salinity", "31", "--temp", "52F", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "35.10 mS/cm   52.0 F       0.0 ft  31.00")
	// Standard seawater reads salinity 35 at 15 C.
	has(t, run("salinity", "--conductivity", "42.914", "--temp", "14.9964C"), "35.00")
}

func TestSalinityOutOfReach(t *testing.T) {
	r := run("salinity", "--conductivity", "2mS/cm", "--temp", "10C")
	code(t, r, cli.Findings)
	has(t, r, "Check: the scale holds from salinity 2 to 42, not 1.46: the salinity is out of the scale's reach.")
	refused(t, run("salinity", "--salinity", "50", "--temp", "10C"), "the scale holds from salinity 2 to 42")
	refused(t, run("salinity", "--salinity", "31", "--temp", "40C"), "the scale holds from -2 C to 35 C")
}

func TestSalinityLogFeedsTheCycle(t *testing.T) {
	r := run("salinity", tankProbe, "--depth", "0.5m")
	code(t, r, cli.OK)
	has(t, r, "time              temp  salinity", "2025-04-08 05:00  7.2   30.6", "96 readings, salinity 30.60 to 30.90.")
	// The CSV form is a tank log, the same as the probe's own salinity column.
	r = run("salinity", tankProbe, "--depth", "0.5m", "--format", "csv")
	code(t, r, cli.OK)
	want, err := os.ReadFile("../../examples/tank-log.csv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(string(want), "\n")
	if r.out != strings.Join(lines[:97], "") {
		t.Errorf("the probe log does not give back the tank log:\n%s", r.out[:200])
	}
	p := filepath.Join(t.TempDir(), "tank.csv")
	if err := os.WriteFile(p, []byte(r.out), 0o644); err != nil {
		t.Fatal(err)
	}
	has(t, run("cycle", p, "--species", "pacific"), "breach, clock restarted  2025-04-08 04:45  2025-04-08 06:30")
}

func TestSalinityLogOutOfReach(t *testing.T) {
	p := writeSheet(t, "time,temp,conductivity\n2025-04-07 08:00,10,34\n\n2025-04-07 08:15,10,1.5mS/cm\n")
	r := run("salinity", p)
	code(t, r, cli.Findings)
	has(t, r, "Check: 1 reading of 2 lie outside the scale's reach")
	r = run("salinity", p, "--format", "json")
	var doc struct {
		Readings []struct {
			Salinity float64 `json:"salinity"`
		} `json:"readings"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Readings) != 2 || doc.Readings[1].Salinity > 2 {
		t.Errorf("%v %+v", err, doc)
	}
	for text, why := range map[string]string{
		"":                         "empty",
		"time,temp\n":              "no conductivity column",
		"time,temp,conductivity\n": "no readings",
		"time,temp,conductivity\n\n08:00,warm,34\n": "line 3",
		"time,temp,conductivity\n08:00,10,salty\n":  "is not a conductivity",
		"time,temp,conductivity\n08:00,10\n":        "short",
	} {
		r := run("salinity", writeSheet(t, text))
		code(t, r, cli.Failed)
		if !strings.Contains(r.err, why) {
			t.Errorf("%q: %s", text, r.err)
		}
	}
}

func TestSalinityJSON(t *testing.T) {
	var doc struct {
		MS  float64 `json:"conductivity_ms_cm"`
		Sal float64 `json:"salinity"`
	}
	r := run("salinity", "--salinity", "31", "--temp", "11C", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.MS != 35.007 || doc.Sal != 31 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestSalinityRefusals(t *testing.T) {
	refused(t, run("salinity"), "give --conductivity or --salinity")
	refused(t, run("salinity", "--conductivity", "34", "--salinity", "31", "--temp", "10C"), "one of them")
	refused(t, run("salinity", "--conductivity", "34"), "give --temp")
	refused(t, run("salinity", "--conductivity", "34", "--temp", "warm"), "--temp")
	refused(t, run("salinity", "--conductivity", "salty", "--temp", "10C"), "--conductivity")
	refused(t, run("salinity", "--conductivity", "34", "--temp", "10C", "--depth", "-1m"), "--depth")
	refused(t, run("salinity", tankProbe, "--temp", "10C"), "drop --conductivity")
	refused(t, run("salinity", tankProbe, tankProbe), "at most one probe log")
	code(t, run("salinity", "missing.csv"), cli.Failed)
}
