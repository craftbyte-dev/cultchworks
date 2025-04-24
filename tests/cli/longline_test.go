package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

var line = []string{"longline", "--length", "100m", "--spacing", "0.5m", "--dropper", "6m", "--crop", "12kg/m",
	"--buoy", "200L"}

func TestLonglineSizes(t *testing.T) {
	r := run(line...)
	code(t, r, cli.OK)
	has(t, r, "droppers                 201 of 6.00 m", "crop at harvest          14.47 t",
		"its weight in the water  3484 kg", "a buoy lifts             197.0 kg", "buoys needed             26, one every 3.85 m",
		"A 100 m line of blue mussel keeps 30% of the buoys' lift back for swell and fouling.")
	// Oysters in lantern nets pull harder for the same crop.
	has(t, run(with(line, "--species", "pacific")...), "its weight in the water  5746 kg", "buoys needed             42")
	code(t, run(with(line, "--buoys", "26")...), cli.OK)
}

func TestLonglineShort(t *testing.T) {
	r := run(with(line, "--buoys", "22", "--units", "us")...)
	code(t, r, cli.Findings)
	has(t, r, "its weight in the water   7681 lb", "lift spare with 22 buoys  20%",
		"Check: 22 buoys leave 20% of their lift spare, under the 30% kept for swell and fouling; it needs 26.")
	r = run("longline", "--length", "330ft", "--spacing", "20in", "--dropper", "20ft", "--crop", "8lb/ft", "--buoy",
		"50gal", "--buoys", "10")
	code(t, r, cli.Findings)
	has(t, r, "droppers                  199 of 6.10 m", "Check: 10 buoys cannot hold the crop up: the line sinks; it needs 27.")
}

func TestLonglineJSON(t *testing.T) {
	var doc struct {
		Droppers int     `json:"droppers"`
		Load     float64 `json:"load_kg"`
		Buoys    int     `json:"buoys"`
		Spare    float64 `json:"spare"`
	}
	r := run(with(line, "--format", "json", "--buoys", "30")...)
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Droppers != 201 || doc.Buoys != 26 ||
		doc.Load != 3484 || doc.Spare < 0.41 || doc.Spare > 0.42 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestLonglineRefusals(t *testing.T) {
	refused(t, run("longline"), "give --length")
	refused(t, run(with(line, "--species", "kelp")...), "--species")
	refused(t, run(with(line, "--length", "3km")...), "at most 2000 m")
	refused(t, run(with(line, "--spacing", "200m")...), "further apart")
	refused(t, run(with(line, "--dropper", "40m")...), "at most 30 m")
	refused(t, run(with(line, "--crop", "12kg")...), "a weight on a length")
	refused(t, run(with(line, "--crop", "12/m")...), "--crop")
	refused(t, run(with(line, "--crop", "12kg/L")...), "--crop")
	refused(t, run(with(line, "--crop", "0kg/m")...), "above zero")
	refused(t, run(with(line, "--crop", "200kg/m")...), "at most 100 kg")
	refused(t, run(with(line[:7], "--buoy", "200L")...), "give --crop")
	refused(t, run(with(line, "--buoy", "0.5L")...), "5 to 2000 litres")
	refused(t, run(with(line, "--buoy", "3m3")...), "5 to 2000 litres")
	refused(t, run(with(line, "--buoys", "-2")...), "--buoys")
}
