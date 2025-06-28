package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// asSpreadsheet writes a copy of an example as a spreadsheet saves it: a byte order mark
// at the head and Windows line endings.
func asSpreadsheet(t *testing.T, example string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../examples", example))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), example)
	text := "\xef\xbb\xbf" + strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n", "\r\n")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Every file a command reads may come from a spreadsheet, and reads as the original.
func TestASpreadsheetsFileReadsTheSame(t *testing.T) {
	for _, c := range []struct {
		example string
		args    []string
	}{
		{"ecoli-results.csv", []string{"classify", "@", "--on", "2025-02-28"}},
		{"toxin-results.csv", []string{"toxins", "@"}},
		{"phyto-counts.csv", []string{"bloom", "@"}},
		{"creek-rain.csv", []string{"closure", "@"}},
		{"bay3-temps.csv", []string{"water", "@"}},
		{"creek-temps.csv", []string{"spawning", "@", "--species", "mussel"}},
		{"tank-log.csv", []string{"cycle", "@", "--species", "pacific"}},
		{"tank-probe.csv", []string{"salinity", "@"}},
		{"consignment.csv", []string{"chain", "@", "--species", "pacific"}},
		{"b24-07-grading.csv", []string{"grade", "@", "--species", "pacific"}},
		{"saltings.json", []string{"info", "@"}},
		{"bay3-tide.json", []string{"tide", "@", "--from", "2025-03-01"}},
		{"costs.json", []string{"cost", record, "--prices", "@"}},
	} {
		plain := make([]string, len(c.args))
		sheet := make([]string, len(c.args))
		for i, a := range c.args {
			plain[i], sheet[i] = a, a
			if a == "@" {
				plain[i], sheet[i] = filepath.Join("../../examples", c.example), asSpreadsheet(t, c.example)
			}
		}
		want, got := run(plain...), run(sheet...)
		if got.code != want.code || got.out != want.out || (got.err == "") != (want.err == "") {
			t.Errorf("%s from a spreadsheet: exit %d, not %d\n%s", c.example, got.code, want.code, got.err)
		}
	}
}

// A record saved from a spreadsheet takes a new event and is written back without the mark.
func TestARecordFromASpreadsheetIsWrittenClean(t *testing.T) {
	p := asSpreadsheet(t, "saltings.json")
	code(t, run("record", "grade", p, "--lot", "B24-07", "--on", "2025-03-11", "--count", "110000", "--size", "44mm"), cli.OK)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "{\n") || strings.Contains(string(data), "\r") {
		t.Errorf("%q", data[:20])
	}
	code(t, run("lint", p), cli.OK)
}

// Only a mark at the head is passed over: one inside the first heading is still read.
func TestAMarkInsideIsNotSkipped(t *testing.T) {
	p := writeSheet(t, "date,\xef\xbb\xbfarea,ecoli\n2025-01-01,A,10\n")
	refused := run("classify", p)
	if refused.code != cli.Failed || !strings.Contains(refused.err, "area") {
		t.Errorf("exit %d %q", refused.code, refused.err)
	}
}
