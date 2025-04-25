package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

var moored = []string{"mooring", "--droppers", "201", "--dropper", "6m", "--diameter", "0.2m", "--current", "1kn"}

func TestMooringAcross(t *testing.T) {
	r := run(moored...)
	code(t, r, cli.OK)
	has(t, r, "pull on one dropper      0.20 kN", "pull on the line         39.26 kN", "at each end              19.63 kN",
		"concrete block each end  11646 kg",
		"0.51 m/s of current across the line; anchors sized at 2 times their share of the pull.")
	has(t, run(with(moored, "--anchor", "embedment", "--units", "us")...), "drag embedment anchor in sand each end  883 lb",
		"1.00 kn of current across the line")
	// Half the current, a quarter of the pull.
	has(t, run(with(moored, "--current", "0.5kn")...), "pull on the line         9.81 kN")
}

func TestMooringAlong(t *testing.T) {
	r := run(with(moored, "--along", "--have", "1t")...)
	code(t, r, cli.Findings)
	has(t, r, "pull on the line         4.39 kN", "concrete block each end  1301 kg", "the anchor given holds   3.37 kN",
		"Check: a 1000 kg concrete block at each end holds 3.37 kN against 2.19 kN of pull, 4.39 kN with the margin; "+
			"it needs 1301 kg.")
	code(t, run(with(moored, "--along", "--have", "1.31t")...), cli.OK)
}

func TestMooringJSON(t *testing.T) {
	var doc struct {
		Force  float64 `json:"force_kn"`
		Anchor float64 `json:"anchor_kg"`
		Holds  float64 `json:"holds_kn"`
	}
	r := run(with(moored, "--anchor", "embedment", "--have", "500kg", "--format", "json")...)
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Force != 39.258 || doc.Anchor != 400 ||
		doc.Holds != 49.033 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestMooringRefusals(t *testing.T) {
	refused(t, run("mooring"), "--droppers")
	refused(t, run(with(moored, "--droppers", "0")...), "--droppers")
	refused(t, run(with(moored, "--dropper", "50m")...), "at most 30 m")
	refused(t, run(with(moored, "--diameter", "2m")...), "at most 1 m")
	refused(t, run(with(moored, "--current", "12kn")...), "at most 5 m/s")
	refused(t, run(with(moored, "--current", "1m")...), "--current")
	refused(t, run(with(moored, "--anchor", "grapnel")...), "block or embedment")
	refused(t, run(with(moored, "--have", "heavy")...), "--have")
	refused(t, run(with(moored, "spare")...), "spare")
}
