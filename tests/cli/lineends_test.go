package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The example files are compared byte for byte with what the commands write, so a
// checkout must keep their line endings as they were committed, on Windows too.
func TestExamplesKeepTheirLineEndings(t *testing.T) {
	paths, err := filepath.Glob("../../examples/*")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) < 10 {
		t.Fatalf("only %d example files", len(paths))
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if i := bytes.IndexByte(data, '\r'); i >= 0 {
			t.Errorf("%s has a carriage return at byte %d: check .gitattributes", filepath.Base(p), i)
		}
		if len(data) > 0 && data[len(data)-1] != '\n' {
			t.Errorf("%s does not end in a newline", filepath.Base(p))
		}
	}
}
