package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// Every command that reads a file names it when the file will not do, and says nothing
// of it when it is not there but the system's own words.
func TestABadFileIsNamed(t *testing.T) {
	dir := t.TempDir()
	bad := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	csv := bad("bad.csv", "nothing,here\n1,2\n")
	json := bad("bad.json", "{\"nothing\": 1}\n")
	for _, c := range []struct {
		args []string
		path string
	}{
		{[]string{"classify", csv}, csv},
		{[]string{"toxins", csv}, csv},
		{[]string{"bloom", csv}, csv},
		{[]string{"closure", csv}, csv},
		{[]string{"cycle", csv, "--species", "pacific"}, csv},
		{[]string{"chain", csv, "--species", "pacific"}, csv},
		{[]string{"grade", csv, "--species", "pacific"}, csv},
		{[]string{"water", csv}, csv},
		{[]string{"tide", json, "--from", "2025-03-01"}, json},
		{[]string{"info", json}, json},
		{[]string{"cost", record, "--prices", json}, json},
		{[]string{"monitoring", "--counts", csv}, csv},
	} {
		r := run(c.args...)
		want := "cultchworks " + c.args[0] + ": " + c.path + ": "
		if r.code != cli.Failed || !strings.HasPrefix(r.err, want) {
			t.Errorf("%v: exit %d %q", c.args, r.code, r.err)
		}
		missing := append([]string(nil), c.args...)
		for i, a := range missing {
			if a == c.path {
				missing[i] = filepath.Join(dir, "missing")
			}
		}
		if r := run(missing...); r.code != cli.Failed || strings.Count(r.err, filepath.Join(dir, "missing")) != 1 {
			t.Errorf("%v: exit %d %q", missing, r.code, r.err)
		}
	}
}
