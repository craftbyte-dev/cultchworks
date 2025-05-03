package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// copyRecord puts a copy of the example record somewhere the test may change it.
func copyRecord(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "farm.json")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRecordASeason(t *testing.T) {
	p := copyRecord(t)
	r := run("record", "grade", p, "--lot", "B24-07", "--on", "2025-03-11", "--count", "110000", "--size", "44mm")
	code(t, r, cli.OK)
	if r.out != "Recorded: grade B24-07 on 2025-03-11; 110000 alive in Bay 3.\n" {
		t.Errorf("%q", r.out)
	}
	steps := [][]string{
		{"harvest", p, "--lot", "B24-04", "--on", "2025-03-12", "--count", "9000", "--weight", "0.3t"},
		{"move", p, "--lot", "B24-07", "--on", "2025-03-20", "--to", "Creek"},
		{"loss", p, "--lot", "B24-07", "--on", "2025-04-01", "--count", "1200"},
		{"place", p, "--lot", "B25-03", "--species", "Pacific", "--area", "Outfall", "--on", "2025-03-14", "--count",
			"50000", "--size", "0.4in"},
	}
	for _, s := range steps {
		code(t, run(append([]string{"record"}, s...)...), cli.OK)
	}
	r = run("info", p, "--on", "2025-04-01")
	has(t, r, "B24-04  pacific  Bay 3       2024-04-10  87300   55 mm  80%       9000, 0.30 t",
		"B24-07  pacific  Creek       2024-07-15  108800  44 mm  73%       none",
		"B25-03  pacific  Outfall     2025-03-14  50000   10 mm  100%      none")
	code(t, run("lint", p), cli.OK)
}

func TestRecordRefusesWhatLintWould(t *testing.T) {
	p := copyRecord(t)
	before, _ := os.ReadFile(p)
	for args, why := range map[string]string{
		"move --lot B24-07 --on 2025-01-01 --to Creek":                                         "comes before 2025-02-04",
		"move --lot B24-07 --on 2025-03-01 --to Sound":                                         `area "Sound" is not in the record`,
		"grade --lot B24-07 --on 2025-03-01 --count 200000 --size 50mm":                        "a grade keeps 0 to the 113000 alive",
		"harvest --lot B24-04 --on 2025-03-12 --count 9000 --weight 1t":                        "111 g each is far from the 30 g",
		"place --lot B24-07 --species pacific --area Bay --on 2025-03-01 --count 1 --size 9mm": "there is a lot B24-07",
		"loss --lot Z9 --on 2025-03-01 --count 1":                                              "there is no lot Z9",
	} {
		words := append([]string{"record"}, strings.Fields(args)...)
		words = append(words[:2], append([]string{p}, words[2:]...)...)
		r := run(words...)
		if r.code == cli.OK || !strings.Contains(r.err, why) {
			t.Errorf("%s: exit %d %q", args, r.code, r.err)
		}
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Error("a refused change was written")
	}
}

func TestRecordDryRun(t *testing.T) {
	p := copyRecord(t)
	before, _ := os.ReadFile(p)
	r := run("record", "loss", p, "--lot", "B24-07", "--on", "2025-03-01", "--count", "1", "--dry-run")
	code(t, r, cli.OK)
	if !strings.HasPrefix(r.out, string(before[:200])) || !strings.Contains(r.out, `"kind": "loss",`) {
		t.Errorf("%s", r.out[:300])
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Error("a dry run wrote the record")
	}
}

func TestRecordOnAProblemRecord(t *testing.T) {
	p := writeSheet(t, `{"farm": "", "areas": [], "lots": []}`)
	r := run("record", "loss", p, "--lot", "A", "--on", "2025-03-01", "--count", "1")
	code(t, r, cli.Failed)
	has(t, result{out: r.err}, "the record has problems already; lint it")
}

func TestRecordRefusals(t *testing.T) {
	refused(t, run("record"), "give what to record")
	refused(t, run("record", "grade", record, "extra"), "give what to record")
	refused(t, run("record", "grade", record), "--lot")
	refused(t, run("record", "grade", record, "--lot", "A", "--on", "soon"), "--on")
	refused(t, run("record", "shuck", record, "--lot", "A", "--on", "2025-03-01"), `"shuck" is not place`)
	refused(t, run("record", "place", record, "--lot", "A", "--on", "2025-03-01"), "--species and --area")
	refused(t, run("record", "place", record, "--lot", "A", "--on", "2025-03-01", "--species", "pacific", "--area",
		"Bay 3"), "give --size")
	refused(t, run("record", "grade", record, "--lot", "A", "--on", "2025-03-01", "--size", "big"), "--size")
	refused(t, run("record", "move", record, "--lot", "A", "--on", "2025-03-01"), "--to")
	refused(t, run("record", "harvest", record, "--lot", "A", "--on", "2025-03-01", "--count", "1"), "give --weight")
	code(t, run("record", "loss", "missing.json", "--lot", "A", "--on", "2025-03-01", "--count", "1"), cli.Failed)
}
