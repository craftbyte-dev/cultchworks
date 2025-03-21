package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestStockOysters(t *testing.T) {
	r := run("stock", "--species", "pacific", "--count", "120000", "--size", "22mm")
	code(t, r, cli.OK)
	has(t, r, "batch      120000 at 22 mm, 275 kg", "a bag      1200 oysters, 2.8 kg", "trestles   17, in 51 m of row",
		"foreshore  306 m2", "Grade them up into the next mesh at 25 mm.")
	r = run("stock", "--species", "pacific", "--count", "20000", "--size", "80mm", "--per-bag", "180")
	code(t, r, cli.Findings)
	has(t, r, "Check: a bag of 180 weighs 15.3 kg, over the 14 kg a trestle and a back can take.")
	// The coarsest mesh has none to grade up into.
	r = run("stock", "--species", "pacific", "--count", "20000", "--size", "80mm")
	code(t, r, cli.OK)
	if indexOf(r.out, "Grade them up") >= 0 {
		t.Error("no mesh past 20 mm")
	}
}

func TestStockMusselsAndClams(t *testing.T) {
	r := run("stock", "--species", "mussel", "--count", "90000", "--size", "12mm", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "batch        90000 at 0.47 in, 30 lb", "rope socked  492 ft")
	r = run("stock", "--species", "manila", "--count", "40000", "--size", "0.4g")
	has(t, r, "ground sown  100 m2")
	var doc map[string]any
	r = run("stock", "--species", "manila", "--count", "40000", "--size", "10mm", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc["ground_m2"] != 100.0 {
		t.Errorf("%v %v", err, doc)
	}
	r = run("stock", "--species", "pacific", "--count", "1000", "--size", "30mm", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc["mesh_mm"] != 9.0 || doc["bags"] != 2.0 {
		t.Errorf("%v %v", err, doc)
	}
}

func TestStockRefusals(t *testing.T) {
	refused(t, run("stock"), "give the --species")
	refused(t, run("stock", "--species", "whelk", "--count", "10", "--size", "20mm"), "--species")
	refused(t, run("stock", "--species", "pacific", "--count", "10", "--size", "x"), "--size")
	refused(t, run("stock", "--species", "pacific", "--count", "-5", "--size", "20mm"), "1 to 100 million")
	refused(t, run("stock", "--species", "pacific", "--count", "10", "--size", "2mm"), "too small for a bag")
	refused(t, run("stock", "--species", "pacific", "--count", "ten", "--size", "20mm"), "invalid value")
}
