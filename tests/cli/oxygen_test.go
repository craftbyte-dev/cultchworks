package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

var tank = []string{"oxygen", "--temp", "11C", "--salinity", "31", "--species", "pacific", "--stock", "600kg", "--flow",
	"45l/min"}

func TestOxygenTank(t *testing.T) {
	r := run(tank...)
	code(t, r, cli.OK)
	has(t, r, "saturation           9.06 mg/L", "the stock takes      3.6 g an hour",
		"the flow brings      11.0 g an hour above 5.0 mg/L", "the tank settles at  7.71 mg/L",
		"the flow keeps       at most 1808 kg of Pacific oyster", "At 11.0 C, salinity 31.0 and 1.000 atm.")
	// Asking for more oxygen keeps less stock.
	has(t, run(with(tank, "--least", "7mg/L")...), "at most 917 kg of Pacific oyster")
	has(t, run(with(tank, "--units", "us")...), "at most 3985 lb of Pacific oyster", "At 51.8 F")
}

func TestOxygenOverstocked(t *testing.T) {
	r := run("oxygen", "--temp", "18C", "--salinity", "31", "--species", "mussel", "--stock", "2000kg", "--flow",
		"45l/min", "--measured", "4.2")
	code(t, r, cli.Findings)
	has(t, r, "measured             4.20 mg/L, 53% of saturation", "the tank settles at  0.00 mg/L",
		"Check: the water holds 4.20 mg/L, under the 5.0 mg/L the stock needs.",
		"Check: 2000 kg of blue mussel takes more than the flow brings: the tank falls to 0.00 mg/L; hold at most "+
			"418 kg or run more water.")
}

func TestOxygenReadings(t *testing.T) {
	r := run("oxygen", "--temp", "11C", "--salinity", "31", "--percent", "85", "--altitude", "300m")
	code(t, r, cli.OK)
	has(t, r, "saturation  8.74 mg/L", "measured    7.43 mg/L, 85% of saturation", "0.965 atm")
	// The pressure a barometer gives does the same as the height.
	has(t, run("oxygen", "--temp", "11C", "--salinity", "31", "--pressure", "977.8"), "saturation  8.74 mg/L")
	has(t, run("oxygen", "--temp", "20C", "--salinity", "0", "--measured", "9.092ppm"), "100% of saturation")
	// Warm brackish water cannot hold what is asked of it.
	r = run("oxygen", "--temp", "30C", "--salinity", "35", "--least", "7")
	code(t, r, cli.Findings)
	has(t, r, "Check: saturated water holds only 6.24 mg/L, under the 7.0 mg/L asked for.")
}

func TestOxygenJSON(t *testing.T) {
	var doc struct {
		Sat    float64 `json:"saturation_mg_l"`
		Most   float64 `json:"most_kg"`
		Steady float64 `json:"steady_mg_l"`
	}
	r := run(with(tank, "--format", "json")...)
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Sat != 9.059 || doc.Most < 1807 || doc.Most > 1809 ||
		doc.Steady < 7.7 || doc.Steady > 7.72 {
		t.Errorf("%v %+v\n%s", err, doc, r.out)
	}
}

func TestOxygenRefusals(t *testing.T) {
	refused(t, run("oxygen"), "give --temp")
	refused(t, run("oxygen", "--temp", "11C"), "--salinity")
	refused(t, run("oxygen", "--temp", "boiling", "--salinity", "31"), "--temp")
	refused(t, run(with(tank, "--measured", "7", "--percent", "80")...), "not both")
	refused(t, run(with(tank, "--altitude", "10m", "--pressure", "1000")...), "not both")
	refused(t, run(with(tank, "--altitude", "9000m")...), "--altitude")
	refused(t, run(with(tank, "--pressure", "20")...), "--pressure")
	refused(t, run(with(tank, "--measured", "lots")...), "--measured")
	refused(t, run(with(tank, "--percent", "-5")...), "--percent")
	refused(t, run(with(tank, "--least", "-1")...), "--least")
	refused(t, run("oxygen", "--temp", "11C", "--salinity", "31", "--species", "pacific"), "together")
	refused(t, run(with(tank, "--species", "whelk")...), "--species")
	refused(t, run(with(tank, "--stock", "0kg")...), "--stock")
	refused(t, run(with(tank, "--flow", "45")...), "--flow")
	refused(t, run(with(tank, "spare")...), "spare")
}
