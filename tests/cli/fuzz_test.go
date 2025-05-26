package cli_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// splitArgs splits a command line at spaces, keeping double quoted words whole.
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case r == ' ' && !quoted:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// copyExamples copies the examples folder into a fresh directory, so runs that write
// files leave the repository alone.
func copyExamples(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	dst := filepath.Join(dir, "examples")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join("../../examples", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSplitArgs(t *testing.T) {
	got := splitArgs(`keep --species pacific  --harvested "2025-03-10 06:00"`)
	want := []string{"keep", "--species", "pacific", "--harvested", "2025-03-10 06:00"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%q", got)
	}
}

// FuzzRun takes the help examples, which are known to run, and changes one word of one
// of them, drops it, or adds one. Whatever comes of it, a command must answer with one of
// its four exit codes, say why on stderr when it refuses, and never panic. It works in a
// copy of the examples, since the record, new, schema and the report write files.
func FuzzRun(f *testing.F) {
	names := cli.Commands()
	lines := make([][]string, len(names))
	for i, n := range names {
		lines[i] = splitArgs(strings.TrimPrefix(cli.Example(n), "cultchworks "))
	}
	for i := range lines {
		f.Add(uint8(i), uint8(1), "x", uint8(0))
		f.Add(uint8(i), uint8(2), "-1", uint8(1))
		f.Add(uint8(i), uint8(3), "", uint8(2))
		f.Add(uint8(i), uint8(1), "--format=json", uint8(2))
	}
	dir := copyExamples(f)
	wd, err := os.Getwd()
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, which, at uint8, word string, how uint8) {
		// a changed word can name a file to write anywhere, so each run works in the copy
		// and comes back before the fuzzer next looks at the working directory
		if err := os.Chdir(dir); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chdir(wd) }()
		args := append([]string(nil), lines[int(which)%len(lines)]...)
		i := 1 + int(at)%max(1, len(args)-1)
		if i >= len(args) {
			i = len(args) - 1
		}
		switch how % 3 {
		case 0:
			args[i] = word
		case 1:
			args = append(args[:i], args[i+1:]...)
		default:
			args = append(args[:i], append([]string{word}, args[i:]...)...)
		}
		var out, errb bytes.Buffer
		code := cli.Run(args, strings.NewReader(""), &out, &errb)
		if code < cli.OK || code > cli.Findings {
			t.Fatalf("%q: exit %d", args, code)
		}
		if (code == cli.Usage || code == cli.Failed) && errb.Len() == 0 {
			t.Fatalf("%q: exit %d with nothing said", args, code)
		}
		_, _ = io.Copy(io.Discard, &out)
	})
}
