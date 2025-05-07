package cli_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestInventory(t *testing.T) {
	r := run("inventory", record, "--on", "2025-01-31")
	code(t, r, cli.OK)
	has(t, r, "area        species  grade   count   weight", "Bay 3       pacific  4       8003    455 kg",
		"Bay 3       pacific  under   210843  3018 kg", "Longline 1  mussel   market  35863   475 kg",
		"The farm on 2025-01-31: 467300 alive, 6.52 t; 12% of it at a size to sell, 2.09 t.")
	// One area, in US units; the clams have grown to the market by late February.
	r = run("inventory", record, "--area", "Creek", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "Creek  manila   market  1404   30 lb", "Creek on 2025-02-24: 102000 alive, 2.85 short tons")
	// Before anything was placed there is nothing to count.
	has(t, run("inventory", record, "--on", "2023-01-01"), "The farm on 2023-01-01: 0 alive, 0.00 t; 0% of it")
}

func TestInventoryJSONAddsUp(t *testing.T) {
	var doc struct {
		Stock []struct {
			Count float64 `json:"count"`
			Kg    float64 `json:"kg"`
		} `json:"stock"`
		Ready float64 `json:"ready_count"`
	}
	r := run("inventory", record, "--on", "2025-01-31", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	n := 0.0
	for _, s := range doc.Stock {
		n += s.Count
	}
	// Each band is rounded to a whole animal, so the total may be off by one a band.
	if math.Abs(n-467300) > float64(len(doc.Stock)) || doc.Ready < 50000 || doc.Ready > 60000 {
		t.Errorf("%v %v", n, doc.Ready)
	}
}

func TestInventoryRefusals(t *testing.T) {
	refused(t, run("inventory"), "give one farm record")
	refused(t, run("inventory", record, "--area", "Sound"), `"Sound" is not in the record`)
	refused(t, run("inventory", record, "--on", "soon"), "--on")
	code(t, run("inventory", "missing.json"), cli.Failed)
}
