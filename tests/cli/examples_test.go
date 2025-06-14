package cli_test

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// inExamples runs the test from a copy of the examples, so an example that writes a file
// writes it there and the paths the examples give resolve.
func inExamples(t *testing.T) {
	t.Helper()
	dir := copyExamples(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

func exampleArgs(t *testing.T, name string) []string {
	t.Helper()
	words := splitArgs(cli.Example(name))
	if len(words) < 2 || words[0] != "cultchworks" || words[1] != name {
		t.Fatalf("the example of %s is %q", name, cli.Example(name))
	}
	return words[1:]
}

// usageOf is the usage help gives for a command, which names the options it takes.
func usageOf(t *testing.T, name string) string {
	t.Helper()
	out := run("help", name).out
	at := strings.Index(out, "example:")
	if at < 0 {
		t.Fatalf("help %s gives no example", name)
	}
	return out[:at]
}

func TestEveryExampleRuns(t *testing.T) {
	inExamples(t)
	for _, name := range cli.Commands() {
		r := run(exampleArgs(t, name)...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Errorf("%s: exit %d\n%s", name, r.code, r.err)
			continue
		}
		if strings.TrimSpace(r.out) == "" {
			t.Errorf("%s writes nothing", name)
		}
		if r.err != "" {
			t.Errorf("%s writes to stderr on success: %s", name, r.err)
		}
		// A finding is always written as one.
		if (r.code == cli.Findings) != strings.Contains(r.out, "Check: ") {
			t.Errorf("%s: exit %d with output\n%s", name, r.code, r.out)
		}
	}
}

// Each form a command writes holds together: json parses, csv rows have the header's
// cells, markdown is a table, and the exit code is the plain one.
func TestEveryExampleWritesEachForm(t *testing.T) {
	inExamples(t)
	forms := 0
	for _, name := range cli.Commands() {
		if !strings.Contains(usageOf(t, name), "--format") {
			continue
		}
		forms++
		args := exampleArgs(t, name)
		plain := run(args...)
		with := func(form string) result {
			r := run(append(append([]string(nil), args...), "--format", form)...)
			if r.code != plain.code {
				t.Errorf("%s --format %s: exit %d, not %d\n%s", name, form, r.code, plain.code, r.err)
			}
			return r
		}
		var doc any
		if r := with("json"); json.Unmarshal([]byte(r.out), &doc) != nil {
			t.Errorf("%s --format json: %q", name, r.out)
		}
		r := with("csv")
		records, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
		if err != nil || len(records) < 2 {
			t.Errorf("%s --format csv: %v %q", name, err, r.out)
		}
		for i, rec := range records {
			if len(rec) != len(records[0]) {
				t.Errorf("%s --format csv: row %d has %d cells of %d", name, i, len(rec), len(records[0]))
			}
		}
		if r := with("markdown"); !strings.HasPrefix(r.out, "| ") || !strings.Contains(r.out, "|---|") {
			t.Errorf("%s --format markdown: %q", name, r.out)
		}
	}
	if forms < 25 {
		t.Errorf("only %d commands write more than one form", forms)
	}
}

// metric finds a figure written in a metric unit.
var metric = regexp.MustCompile(`\d (m|mm|kg|t|C|l|l/min|kg/m2)\b`)

func TestEveryExampleWritesUSUnits(t *testing.T) {
	inExamples(t)
	for _, name := range cli.Commands() {
		if !strings.Contains(usageOf(t, name), "--units") {
			continue
		}
		args := exampleArgs(t, name)
		plain := run(args...)
		r := run(append(append([]string(nil), args...), "--units", "us")...)
		if r.code != plain.code {
			t.Errorf("%s --units us: exit %d, not %d\n%s", name, r.code, plain.code, r.err)
		}
		// Where the metric output has a figure in a metric unit, the US one must differ.
		if metric.MatchString(plain.out) && r.out == plain.out {
			t.Errorf("%s --units us writes the same as metric", name)
		}
	}
}
