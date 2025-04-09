package cli_test

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestSpeciesList(t *testing.T) {
	r := run("species")
	code(t, r, cli.OK)
	has(t, r, "key      name            sold from  grows         salinity  purify above",
		"pacific  Pacific oyster  75 mm      8 C to 30 C   12 to 38  8 C")
	r = run("species", "--units", "us")
	has(t, r, "2.95 in", "46 F to 86 F")
}

func TestSpeciesOne(t *testing.T) {
	r := run("species", "Pacific", "oyster")
	code(t, r, cli.OK)
	has(t, r, "grows          8 C to 30 C, best at 20 C", "sold from      75 mm, about 71 g", "grade 1        from 110 g",
		"Pacific oyster, Magallana gigas: an oyster.")
	r = run("species", "mussel", "--units", "us")
	has(t, r, "sold from      1.97 in, about 0.4 oz", "purify from    salinity 19.0", "blue mussel, Mytilus edulis: a mussel.")
	lacks := strings.Contains(r.out, "grade ")
	if lacks {
		t.Error("a mussel has no grades")
	}
}

func TestSpeciesForms(t *testing.T) {
	var list []map[string]any
	r := run("species", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &list); err != nil || len(list) != 5 || list[4]["key"] != "pacific" ||
		list[4]["market_g"] != 71.2 {
		t.Errorf("%v %v", err, list)
	}
	var one map[string]any
	r = run("species", "manila", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &one); err != nil || one["group"] != "clam" || len(one["grades"].([]any)) != 0 {
		t.Errorf("%v %v", err, one)
	}
	r = run("species", "--format", "csv")
	rows, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
	if err != nil || len(rows) != 6 || rows[0][0] != "key" {
		t.Errorf("%v %v", err, rows)
	}
	r = run("species", "native", "--format", "markdown")
	has(t, r, "| figure | value |\n|---|---|\n", "| grade 1 | from 80 g |", "\nnative oyster, Ostrea edulis: an oyster.")
}

func TestSpeciesRefusals(t *testing.T) {
	refused(t, run("species", "whelk"), `no species "whelk"`)
	refused(t, run("species", "--format", "xml"), "--format")
	refused(t, run("species", "--units", "cubits"), "--units")
}
