package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestKeep(t *testing.T) {
	r := run("keep", "--species", "pacific", "--temp", "5C", "--harvested", "2025-03-10 06:00")
	code(t, r, cli.OK)
	has(t, r, "kept at  days out of water", "4 C      12.0", "12 C     5.8",
		"Pacific oyster keeps 10 days 22.8 h out of the water at 5.0 C.",
		"Out of the water 2025-03-10 06:00: use by 2025-03-21 04:47.")
	has(t, run("keep", "--species", "pacific", "--temp", "41F", "--units", "us"), "39 F     12.0", "at 41.0 F")
}

func TestKeepTooWarmOrCold(t *testing.T) {
	r := run("keep", "--species", "mussel", "--temp", "13C", "--harvested", "2025-03-10 06:00", "--now",
		"2025-03-12 06:00")
	code(t, r, cli.Findings)
	has(t, r, "On 2025-03-12 06:00, 15.1 h of their life is left.",
		"Check: 13.0 C is over 10 C: Vibrio grows in them; chill them.")
	r = run("keep", "--species", "mussel", "--temp", "8C", "--harvested", "2025-03-10 06:00", "--now",
		"2025-03-15 06:00")
	code(t, r, cli.Findings)
	has(t, r, "On 2025-03-15 06:00, 0.0 h of their life is left.", "Check: the batch passed its use by of 2025-03-14 09:48.")
	r = run("keep", "--species", "pacific", "--temp", "0C")
	code(t, r, cli.Findings)
	has(t, r, "Check: 0.0 C is under 2 C: the shells gape and the animals die of chill.")
	// The edges themselves are fine.
	code(t, run("keep", "--species", "pacific", "--temp", "2C"), cli.OK)
	code(t, run("keep", "--species", "pacific", "--temp", "10C"), cli.OK)
}

func TestKeepJSON(t *testing.T) {
	var doc struct {
		Days  float64 `json:"days"`
		UseBy string  `json:"use_by"`
		Used  float64 `json:"used"`
		Left  float64 `json:"days_left"`
	}
	r := run("keep", "--species", "pacific", "--temp", "4C", "--harvested", "2025-03-10 06:00", "--now",
		"2025-03-13 06:00", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Days != 12 || doc.UseBy != "2025-03-22 06:00" ||
		doc.Used != 0.25 || doc.Left != 9 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestKeepRefusals(t *testing.T) {
	refused(t, run("keep"), "give --species and --temp")
	refused(t, run("keep", "--species", "whelk", "--temp", "4C"), "--species")
	refused(t, run("keep", "--species", "pacific", "--temp", "cold"), "--temp")
	refused(t, run("keep", "--species", "pacific", "--temp", "50C"), "--temp")
	refused(t, run("keep", "--species", "pacific", "--temp", "4C", "--harvested", "today"), "--harvested")
	refused(t, run("keep", "--species", "pacific", "--temp", "4C", "--now", "2025-03-10 06:00"), "needs --harvested")
	refused(t, run("keep", "--species", "pacific", "--temp", "4C", "--harvested", "2025-03-10 06:00", "--now", "x"), "--now")
	refused(t, run("keep", "--species", "pacific", "--temp", "4C", "--harvested", "2025-03-10 06:00", "--now",
		"2025-03-09 06:00"), "before --harvested")
}
