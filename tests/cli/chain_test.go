package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const consignment = "../../examples/consignment.csv"

func TestChain(t *testing.T) {
	r := run("chain", consignment, "--species", "pacific")
	code(t, r, cli.Findings)
	has(t, r, "logged              2025-03-10 06:00 to 2025-03-13 05:30, 2 days 23.5 h",
		"chilled             2025-03-10 10:30, 4.5 h after harvest", "over 10 C           5.5 h", "life used           28%",
		"life left at 5.4 C  7 days 14.5 h", "Check: it warmed over 10 C again for 1.0 h after it was chilled.")
	r = run("chain", consignment, "--species", "mussel", "--chill-within", "3h", "--units", "us")
	has(t, r, "life used            56%", "Check: it took 4.5 h to chill to 50 F, over the 3.0 h allowed.")
	// Held a day longer before delivery, the same consignment has used more.
	has(t, run("chain", consignment, "--species", "pacific", "--delivered", "2025-03-14 05:30"), "life used           37%")
}

func TestChainBadTrips(t *testing.T) {
	warm := writeSheet(t, "time,temp\n2025-03-10 06:00,14\n2025-03-10 18:00,12\n")
	r := run("chain", warm, "--species", "pacific")
	code(t, r, cli.Findings)
	has(t, r, "chilled              never", "Check: the consignment never got to 10 C.")
	cold := writeSheet(t, "time,temp\n2025-03-10 06:00,8\n2025-03-10 08:00,0.5\n2025-03-10 12:00,4\n")
	has(t, run("chain", cold, "--species", "pacific"), "Check: 4.0 h under 2 C: chill injury.")
	long := writeSheet(t, "time,temp\n2025-03-10 06:00,4\n2025-03-25 06:00,4\n")
	has(t, run("chain", long, "--species", "pacific"), "Check: it used all its life before it was delivered.")
	code(t, run("chain", writeSheet(t, "time,temp\n2025-03-10 06:00,4\n2025-03-11 06:00,4\n"), "--species", "pacific"),
		cli.OK)
}

func TestChainJSON(t *testing.T) {
	var doc struct {
		Chilled string  `json:"chilled"`
		Over    float64 `json:"hours_over"`
		Used    float64 `json:"used"`
	}
	r := run("chain", consignment, "--species", "pacific", "--format", "json")
	code(t, r, cli.Findings)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Chilled != "2025-03-10 10:30" || doc.Over != 5.5 ||
		doc.Used < 0.27 || doc.Used > 0.29 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestChainRefusals(t *testing.T) {
	refused(t, run("chain"), "give one logger file")
	refused(t, run("chain", consignment), "give --species")
	refused(t, run("chain", consignment, "--species", "whelk"), "--species")
	refused(t, run("chain", consignment, "--species", "pacific", "--chill-within", "0h"), "--chill-within")
	refused(t, run("chain", consignment, "--species", "pacific", "--delivered", "soon"), "--delivered")
	refused(t, run("chain", consignment, "--species", "pacific", "--delivered", "2025-03-12 00:00"), "before the last reading")
	code(t, run("chain", "missing.csv", "--species", "pacific"), cli.Failed)
}
