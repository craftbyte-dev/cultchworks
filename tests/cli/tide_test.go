package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const tideSite = "../../examples/bay3-tide.json"

func TestTideTwoDays(t *testing.T) {
	r := run("tide", tideSite, "--from", "2025-03-01", "--days", "2")
	code(t, r, cli.OK)
	has(t, r, "day         time   water  height", "Sat 01 Mar  04:21  high   5.54 m", "Sun 02 Mar  23:33  low    0.68 m",
		"Bay 3 trestles, heights above chart datum.", "The biggest range over 2 days is 4.96 m.")
	r = run("tide", tideSite, "--from", "2025-03-01", "--units", "us")
	has(t, r, "18.2 ft", "The biggest range over 1 day is 16.3 ft.")
}

func TestTideJSON(t *testing.T) {
	var doc struct {
		Site  string `json:"site"`
		Turns []struct {
			At     string  `json:"at"`
			Height float64 `json:"height_m"`
			High   bool    `json:"high"`
		} `json:"turns"`
	}
	r := run("tide", tideSite, "--from", "2025-03-01", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Turns) != 4 || !doc.Turns[0].High ||
		doc.Turns[1].At != "2025-03-01 10:34" || doc.Turns[1].Height != 0.84 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestTideRefusals(t *testing.T) {
	refused(t, run("tide", "--from", "2025-03-01"), "give one site file")
	refused(t, run("tide", tideSite), "give the day")
	refused(t, run("tide", tideSite, "--from", "March"), "--from")
	refused(t, run("tide", tideSite, "--from", "2025-03-01", "--days", "0"), "--days")
	code(t, run("tide", "missing.json", "--from", "2025-03-01"), cli.Failed)
	code(t, run("tide", writeSheet(t, "{}"), "--from", "2025-03-01"), cli.Failed)
}

func TestTideDrawsTheCurve(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tide.svg")
	r := run("tide", tideSite, "--from", "2025-03-01", "--days", "2", "--svg", p)
	code(t, r, cli.OK)
	has(t, r, "Drew the curve in "+p+".")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(data)
	for _, want := range []string{"Bay 3 trestles, height above chart datum", ">mean level<", ">04:21<", ">23:33<", ">m<"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the chart lacks %q", want)
		}
	}
	if n := strings.Count(svg, "<circle "); n != 8 {
		t.Errorf("%d turns marked", n)
	}
	refused(t, run("tide", tideSite, "--from", "2025-03-01", "--svg", p), "is there already")
	// In feet the axis is in feet, and json still draws.
	q := filepath.Join(t.TempDir(), "feet.svg")
	code(t, run("tide", tideSite, "--from", "2025-03-01", "--units", "us", "--format", "json", "--svg", q), cli.OK)
	if data, err := os.ReadFile(q); err != nil || !strings.Contains(string(data), ">ft<") || !strings.Contains(string(data), ">20<") {
		t.Errorf("%v %s", err, data)
	}
}
