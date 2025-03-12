package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// result is what one command line did.
type result struct {
	code     int
	out, err string
}

func run(args ...string) result { return runWith("", args...) }

func runWith(stdin string, args ...string) result {
	var out, errb bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errb)
	return result{code, out.String(), errb.String()}
}

func code(t *testing.T, r result, want int) {
	t.Helper()
	if r.code != want {
		t.Fatalf("exit %d, want %d\nout: %s\nerr: %s", r.code, want, r.out, r.err)
	}
}

// has checks the standard output holds every part.
func has(t *testing.T, r result, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(r.out, p) {
			t.Errorf("output lacks %q:\n%s", p, r.out)
		}
	}
}

// refused checks a command line was refused as unusable, saying why.
func refused(t *testing.T, r result, why string) {
	t.Helper()
	code(t, r, cli.Usage)
	if !strings.Contains(r.err, why) {
		t.Errorf("refusal lacks %q: %s", why, r.err)
	}
}

// writeSheet writes a file into a fresh folder and gives its path.
func writeSheet(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sheet.csv")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}
