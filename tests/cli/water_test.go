package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const seaLog = "../../examples/bay3-temps.csv"

func TestWaterTheExample(t *testing.T) {
	r := run("water", seaLog, "--species", "pacific")
	code(t, r, cli.Findings)
	has(t, r, "month    mean    low     high    readings  degree days", "2024-07  19.0 C  17.8 C  20.0 C  248       340",
		"2888 readings from 2024-01-01 00:00 to 2024-12-31 21:00; 2019 C degree days above the 8 C Pacific oyster starts growing at.",
		"For grow: --water 8.2,8.3,9.7,12.2,15.1,17.6,19.0,18.9,17.5,14.8,12.1,9.6",
		"Check: no reading for 5 days 3.0 h from 2024-10-06 21:00.")
	// A longer gap allowed, and a species that grows from colder water.
	r = run("water", seaLog, "--species", "mussel", "--gap", "1wk", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "66.1 F", "F degree days above the 39 F blue mussel",
		"For grow: --water 8.2,8.3,9.7,12.2,15.1,17.6,19.0,18.9,17.5,14.9,12.1,9.6")
}

func TestWaterFeedsGrow(t *testing.T) {
	r := run("water", seaLog)
	line := r.out[len("For grow: --water ")+indexOf(r.out, "For grow: --water "):]
	line = line[:indexOf(line, "\n")]
	g := run("grow", "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01", "--water", line)
	code(t, g, cli.OK)
	has(t, g, "It reaches 75 mm on")
}

func TestWaterJSON(t *testing.T) {
	var doc struct {
		Months []struct {
			Month string  `json:"month"`
			Mean  float64 `json:"mean_c"`
		} `json:"months"`
		Findings []string `json:"findings"`
	}
	r := run("water", seaLog, "--format", "json", "--gap", "6 days")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Months) != 12 || doc.Months[6].Month != "2024-07" ||
		len(doc.Findings) != 0 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestWaterRefusals(t *testing.T) {
	refused(t, run("water"), "give one temperature log")
	refused(t, run("water", seaLog, "--species", "whelk"), "--species")
	refused(t, run("water", seaLog, "--gap", "12"), "--gap")
	refused(t, run("water", seaLog, "--gap", "-1h"), "--gap")
	code(t, run("water", "missing.csv"), cli.Failed)
	code(t, run("water", writeSheet(t, "time,temp_c\n")), cli.Failed)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
