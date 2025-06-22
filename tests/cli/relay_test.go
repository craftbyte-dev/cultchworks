package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestRelayIntoAFullArea(t *testing.T) {
	r := run("relay", record, "--lot", "O24-05", "--to", "Bay 3", "--on", "2025-02-03", "--log", seaLog)
	code(t, r, cli.Findings)
	has(t, r,
		"  lot     alive  from            to              bags          in          out from",
		"  O24-05  35600  Creek, class B  Bay 3, class A  102, 79 free  2025-02-03  2025-04-03",
		"Relaid 2 months: 59 days of feeding, days under 8 C left out, in the water logged in bay3-temps.csv.",
		`Record the move with: cultchworks record move `+record+` --lot O24-05 --to "Bay 3" --on 2025-02-03`,
		"Check: O24-05 needs 102 bags and Bay 3 has 79 free of its 1260.")
}

// Manila clams stop feeding under 12 C, so a winter relaying runs into June.
func TestRelayInColdWater(t *testing.T) {
	r := run("relay", record, "--lot", "K24-06", "--to", "Longline 1", "--on", "2025-01-15", "--log", seaLog, "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "K24-06  64000  Creek, class B  Longline 1, class A  not bagged  2025-01-15  2025-06-12",
		"days under 54 F left out", "89 days too cold to count put the end back to 2025-06-12.")
	// With no water given every day counts.
	r = run("relay", record, "--lot", "K24-06", "--to", "Longline 1", "--on", "2025-01-15", "--format", "json")
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["out"] != "2025-03-15" || doc["cold_days"] != 0.0 || doc["days"] != 59.0 || doc["bags"] != nil {
		t.Errorf("%v", doc)
	}
}

func TestRelayRefuses(t *testing.T) {
	base := func(more ...string) []string {
		return append([]string{"relay", record, "--on", "2025-02-03"}, more...)
	}
	for _, c := range []struct {
		args []string
		why  string
	}{
		{[]string{"relay", record, "--lot", "O24-05", "--to", "Bay 3"}, "give one farm record, the --lot"},
		{base("--lot", "X", "--to", "Bay 3"), `has no lot "X"`},
		{base("--lot", "O24-05", "--to", "Pool"), `has no area "Pool"`},
		{base("--lot", "B24-07", "--to", "Creek"), "B24-07 is in Bay 3: a class A lot needs no relaying"},
		{base("--lot", "O24-05", "--to", "Outfall"), "a class B lot is relaid in class A water, not class C"},
		{[]string{"relay", record, "--lot", "B24-07", "--to", "Bay 3", "--on", "2024-01-01"}, "B24-07 goes down on 2024-07-15"},
		{base("--lot", "O24-05", "--to", "Bay 3", "--on", "2025-02-30"), "--on"},
		{base("--lot", "O24-05", "--to", "Bay 3", "--water", "1,2,3"), "--water"},
	} {
		refused(t, run(c.args...), c.why)
	}
	// Water too cold the year round to finish.
	refused(t, run(base("--lot", "K24-06", "--to", "Bay 3", "--water", "5,5,5,5,5,5,5,5,5,5,5,5")...),
		"too cold to finish the relaying: Manila clam stops feeding under 12 C")
}
