package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

var batch = []string{"depurate", "--species", "pacific", "--load", "600kg", "--tank", "2400L", "--trays", "12m2",
	"--flow", "45l/min", "--temp", "11C", "--salinity", "31"}

func with(base []string, more ...string) []string {
	return append(append([]string(nil), base...), more...)
}

func TestDepurateAGoodBatch(t *testing.T) {
	r := run(with(batch, "--start", "2025-04-07 08:00")...)
	code(t, r, cli.OK)
	has(t, r, "check               have          need                   ok",
		"water temperature   11.0 C        8.0 C to 20.0 C        yes",
		"load on the trays   50.0 kg/m2    at most 50.0 kg/m2     yes",
		"UV turnover         1.12 an hour  at least 1.00 an hour  yes",
		"600 kg of Pacific oyster in a tank that takes at most 600 kg of them.",
		"In at 2025-04-07 08:00, out at 2025-04-09 02:00.")
	// A longer cycle moves the time out.
	has(t, run(with(batch, "--start", "2025-04-07 08:00", "--hours", "48")...), "out at 2025-04-09 08:00")
	// The same batch written in other units is the same batch.
	r = run("depurate", "--species", "pacific", "--load", "1322.77lb", "--tank", "634.03gal", "--trays", "129.17ft2",
		"--flow", "11.89gpm", "--temp", "51.8F", "--salinity", "31", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "water temperature   51.8 F", "load on the trays   10.2 lb/ft2", "water to shellfish  0.5 gal/lb")
}

func TestDepurateABadBatch(t *testing.T) {
	r := run("depurate", "--species", "manila", "--load", "900kg", "--tank", "2400L", "--trays", "12m2", "--flow",
		"30l/min", "--temp", "10C", "--salinity", "19", "--hours", "36", "--start", "2025-04-07 08:00")
	code(t, r, cli.Findings)
	has(t, r, "water temperature   10.0 C        12.0 C to 20.0 C       NO",
		"In at 2025-04-07 08:00; it may not come out at 2025-04-08 20:00 until every check passes.",
		"Check: the water temperature is 10.0 C; it needs 12.0 C to 20.0 C.",
		"Check: the salinity is 19.0; it needs at least 20.5.",
		"Check: the load on the trays is 75.0 kg/m2; it needs at most 50.0 kg/m2.",
		"Check: the water to shellfish is 2.7 l/kg; it needs at least 3.0 l/kg.",
		"Check: the UV turnover is 0.75 an hour; it needs at least 1.00 an hour.",
		"Check: the cycle is 36 h; it needs at least 42 h.",
		"Check: the tank takes at most 600 kg of Manila clam; split the batch.")
	// One kilo over the tray load is a finding on its own.
	r = run(with(batch[:4], "601kg", "--tank", "2400L", "--trays", "12m2", "--flow", "45l/min", "--temp", "11C",
		"--salinity", "31")...)
	code(t, r, cli.Findings)
	has(t, r, "load on the trays   50.1 kg/m2    at most 50.0 kg/m2     NO")
}

func TestDepurateJSON(t *testing.T) {
	var doc struct {
		Checks []struct {
			Check string   `json:"check"`
			Have  float64  `json:"have"`
			Most  *float64 `json:"most"`
			OK    bool     `json:"ok"`
		} `json:"checks"`
		MostKg   float64  `json:"most_kg"`
		Ready    string   `json:"ready"`
		Findings []string `json:"findings"`
	}
	r := run(with(batch, "--format", "json", "--start", "2025-04-07 08:00")...)
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Checks) != 6 || doc.Checks[4].Have != 1.125 ||
		doc.Checks[0].Most == nil || doc.Checks[1].Most != nil || doc.MostKg != 600 || doc.Ready != "2025-04-09 02:00" ||
		doc.Findings == nil {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestDepurateRefusals(t *testing.T) {
	refused(t, run("depurate"), "give --species")
	refused(t, run(with(batch, "--species", "whelk")...), "--species")
	refused(t, run("depurate", "--species", "pacific"), "give --load")
	refused(t, run(with(batch, "--load", "600")...), "--load")
	refused(t, run(with(batch, "--load", "0kg")...), "--load must be above zero")
	refused(t, run(with(batch, "--tank", "12m2")...), "--tank")
	refused(t, run(with(batch, "--trays", "-1m2")...), "--trays")
	refused(t, run(with(batch, "--flow", "fast")...), "--flow")
	refused(t, run(with(batch, "--temp", "hot")...), "--temp")
	refused(t, run(with(batch, "--temp", "90C")...), "--temp")
	refused(t, run(with(batch[:13])...), "--salinity")
	refused(t, run(with(batch, "--salinity", "50")...), "--salinity")
	refused(t, run(with(batch, "--hours", "0")...), "--hours")
	refused(t, run(with(batch, "--start", "Monday")...), "--start")
	refused(t, run(with(batch, "extra")...), "extra")
}
