package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestSpawningTheExample(t *testing.T) {
	r := run("spawning", seaLog, "--species", "pacific")
	code(t, r, cli.OK)
	has(t, r,
		"  month    mean    degree days  by its end  spawning days",
		"  2024-04  12.2 C  50           51          0",
		"  2024-07  19.0 C  262          666         8",
		"  2024-08  18.9 C  261          927         31",
		"  2024-12  9.6 C   0            1297        0",
		"Pacific oyster ripens after 600 degree days above 10.5 C and spawns in 18 C or warmer, 3 days in a row.",
		"Ripe on 2024-07-24.",
		"Spawning water 2024-07-24 to 2024-09-07 (46 days).",
		"5 days with no reading count no degree days and break a spell.")
	// The gap in October breaks the native oyster's season in two.
	has(t, run("spawning", seaLog, "--species", "native"),
		"Spawning water 2024-07-06 to 2024-10-06 (93 days) and 2024-10-12 to 2024-10-15 (4 days).")
	has(t, run("spawning", seaLog, "--species", "eastern"), "Ripe on 2024-07-28.",
		"The water never holds warm enough to spawn in after.")
}

func TestSpawningInFahrenheit(t *testing.T) {
	has(t, run("spawning", seaLog, "--species", "pacific", "--units", "us"),
		"  2024-07  66.1 F  472          1199        8",
		"Pacific oyster ripens after 1080 degree days above 50.9 F and spawns in 64 F or warmer")
	has(t, run("species", "pacific", "--units", "us"), "ripens after   1080 degree days above 50.9 F")
}

func TestSpawningJSON(t *testing.T) {
	r := run("spawning", seaLog, "--species", "mussel", "--format", "json")
	code(t, r, cli.OK)
	var doc struct {
		Species    string
		Ripe       string
		DegreeDays float64 `json:"degree_days"`
		Spells     []struct {
			From, To string
			Days     int
		}
		Missing int `json:"missing_days"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Species != "mussel" || doc.Ripe != "2024-05-16" || len(doc.Spells) != 2 || doc.Spells[1].Days != 59 || doc.Missing != 5 {
		t.Errorf("%+v", doc)
	}
}

// A log too cold to ripen in says so.
func TestSpawningInColdWater(t *testing.T) {
	p := writeSheet(t, "time,temp_c\n2024-01-01 00:00,6\n2024-01-02 00:00,7\n2024-01-03 00:00,6.5\n")
	r := run("spawning", p, "--species", "pacific")
	code(t, r, cli.OK)
	has(t, r, "It does not ripen: the log gives 0 degree days.")
	r = run("spawning", p, "--species", "pacific", "--format", "json")
	has(t, r, `"spells": []`)
}

func TestSpawningRefuses(t *testing.T) {
	refused(t, run("spawning", seaLog), "give one temperature log and the --species")
	refused(t, run("spawning", "--species", "pacific"), "give one temperature log")
	refused(t, run("spawning", seaLog, "--species", "scallop"), "--species")
	code(t, run("spawning", "missing.csv", "--species", "pacific"), cli.Failed)
}
