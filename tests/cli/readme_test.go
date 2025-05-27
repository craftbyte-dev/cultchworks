package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
	"github.com/craftbyte-dev/cultchworks/version"
)

// sample is one command shown in the README with the output it shows.
type sample struct {
	args []string
	want string
}

func readme(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// readmeSamples finds each command line in the README's code blocks, marked with a dollar
// sign, and the lines that follow it up to the end of the block.
func readmeSamples(t *testing.T) []sample {
	t.Helper()
	var out []sample
	lines := strings.Split(readme(t), "\n")
	for i := 0; i < len(lines); i++ {
		cmd, ok := strings.CutPrefix(lines[i], "$ cultchworks ")
		if !ok {
			continue
		}
		var want []string
		j := i + 1
		for ; j < len(lines) && lines[j] != "```"; j++ {
			want = append(want, lines[j])
		}
		out = append(out, sample{args: splitArgs(cmd), want: strings.Join(want, "\n") + "\n"})
		i = j
	}
	return out
}

// inRoot runs a test's work from the repository's root, where the README's paths start.
func inRoot(t *testing.T) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

func TestReadmeSamplesPrintWhatTheyShow(t *testing.T) {
	samples := readmeSamples(t)
	if len(samples) != 5 {
		t.Fatalf("%d samples", len(samples))
	}
	inRoot(t)
	for _, s := range samples {
		r := run(s.args...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%v: exit %d %q", s.args, r.code, r.err)
		}
		if r.out != s.want {
			t.Errorf("%v printed\n%s\nbut the README shows\n%s", s.args, r.out, s.want)
		}
	}
}

// The table is the overview's sections, in the overview's order.
func TestReadmeTableHoldsTheSections(t *testing.T) {
	text := readme(t)
	placed := map[string]bool{}
	for title, names := range cli.Sections() {
		quoted := make([]string, len(names))
		for i, n := range names {
			quoted[i] = "`" + n + "`"
			placed[n] = true
		}
		row := "| " + title + " | " + strings.Join(quoted, ", ") + " |"
		if !strings.Contains(text, row) {
			t.Errorf("the README's table lacks the row %q", row)
		}
	}
	for _, n := range cli.Commands() {
		if !placed[n] {
			t.Errorf("%s is in no section", n)
		}
	}
}

// Every file the README names is there, and every example file is in its table.
func TestReadmeNamesTheExampleFiles(t *testing.T) {
	text := readme(t)
	found := regexp.MustCompile(`examples/[a-z0-9-]+\.(csv|json)`).FindAllString(text, -1)
	for _, p := range found {
		if _, err := os.Stat(filepath.Join("../..", p)); err != nil {
			t.Errorf("the README names %s: %v", p, err)
		}
	}
	entries, err := os.ReadDir("../../examples")
	if err != nil || len(entries) < 10 {
		t.Fatalf("%d example files, %v", len(entries), err)
	}
	for _, e := range entries {
		if !strings.Contains(text, "| `examples/"+e.Name()+"` | ") {
			t.Errorf("the README's table lacks %s", e.Name())
		}
	}
}

func TestReadmeGivesTheExitCodes(t *testing.T) {
	text := readme(t)
	for _, want := range []string{"exits 0 when everything is in order", "3 when it has a finding",
		"exits 2 when the command line", "1 when a file"} {
		if !strings.Contains(text, want) {
			t.Errorf("the README does not say %q", want)
		}
	}
	if cli.OK != 0 || cli.Failed != 1 || cli.Usage != 2 || cli.Findings != 3 {
		t.Error("the exit codes the README gives have moved")
	}
}

// The completion lines name the shells there are scripts for.
func TestReadmeCompletesTheShells(t *testing.T) {
	text := readme(t)
	for _, s := range cli.Shells {
		if !strings.Contains(text, "cultchworks completion "+s+" > ") {
			t.Errorf("the README gives no line for %s", s)
		}
	}
}

func TestTheReleaseIsTheOneTagged(t *testing.T) {
	// The first release: the stock, the hatchery, the gear, the water, food safety, after
	// harvest and the farm record.
	if version.Number != "0.1.0" {
		t.Errorf("version %s", version.Number)
	}
	has(t, run("version"), "cultchworks 0.1.0")
}
