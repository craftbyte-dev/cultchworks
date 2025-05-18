package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestNewRecordTakesALot(t *testing.T) {
	p := filepath.Join(t.TempDir(), "kestrel.json")
	r := run("new", "--name", "Kestrel Bank", "--area", "North Flat:A:80x6", "--area", "Pool:B", "--out", p)
	code(t, r, cli.OK)
	if r.out != "Wrote "+p+".\n" {
		t.Errorf("%q", r.out)
	}
	code(t, run("lint", p), cli.OK)
	code(t, run("record", "place", p, "--lot", "K25-1", "--species", "pacific", "--area", "North Flat", "--on",
		"2025-04-01", "--count", "20000", "--size", "12mm"), cli.OK)
	has(t, run("info", p), "Kestrel Bank on 2025-04-01.", "North Flat, class A: 20000 alive in 1 lot, 8 of its 480 bags.",
		"Pool, class B: 0 alive in 0 lots.")
	// It will not write over a file.
	refused(t, run("new", "--name", "X", "--area", "A:A", "--out", p), "is there already")
}

func TestNewToHere(t *testing.T) {
	r := run("new", "--name", "  Kestrel Bank ", "--area", "Pool:B")
	code(t, r, cli.OK)
	if !strings.HasPrefix(r.out, "{\n  \"farm\": \"Kestrel Bank\",") || !strings.HasSuffix(r.out, "\"lots\": []\n}\n") {
		t.Errorf("%s", r.out)
	}
}

func TestSchema(t *testing.T) {
	r := run("schema")
	code(t, r, cli.OK)
	has(t, r, `"$schema": "https://json-schema.org/draft/2020-12/schema"`, `"enum": [`, `"harvest"`)
	p := filepath.Join(t.TempDir(), "farm.schema.json")
	code(t, run("schema", "--out", p), cli.OK)
	if data, err := os.ReadFile(p); err != nil || string(data) != r.out {
		t.Errorf("%v", err)
	}
}

func TestNewRefusals(t *testing.T) {
	refused(t, run("new", "--area", "A:A"), "--name")
	refused(t, run("new", "--name", "X"), "at least one --area")
	refused(t, run("new", "--name", "X", "--area", "Pool"), "NAME:CLASS")
	refused(t, run("new", "--name", "X", "--area", ":A"), "NAME:CLASS")
	refused(t, run("new", "--name", "X", "--area", "Pool:A:6"), "trestles x bags")
	refused(t, run("new", "--name", "X", "--area", "Pool:A:0x6"), "trestles x bags")
	refused(t, run("new", "--name", "X", "--area", "Pool:D"), `class "D" is not A, B, C`)
	refused(t, run("new", "--name", "X", "--area", "Pool:A", "--area", "Pool:B"), "a second area has this name")
	refused(t, run("new", "--name", "X", "--area", "Pool:A", "spare"), "spare")
	refused(t, run("schema", "spare"), "spare")
	code(t, run("new", "--name", "X", "--area", "Pool:A", "--out", filepath.Join(t.TempDir(), "no", "x.json")), cli.Failed)
}
