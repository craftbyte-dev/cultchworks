package classify_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/classify"
)

// FuzzRead reads any text as E. coli results, and classes what it reads: every result in
// range, every area given one of the classes.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/ecoli-results.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("date,area,ecoli\n2025-01-01,A,230\n2025-01-01,A,700.5\n")
	f.Add("ecoli,date,area\nnan,2025-01-01,A\n")
	f.Fuzz(func(t *testing.T, text string) {
		rs, err := classify.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		var all []float64
		for _, r := range rs {
			if !(r.EColi >= 0 && r.EColi <= 1e7) {
				t.Fatalf("a result of %v", r.EColi)
			}
			all = append(all, r.EColi)
		}
		names := map[string]bool{classify.Prohibited.Name: true}
		for _, c := range classify.Classes {
			names[c.Name] = true
		}
		if c := classify.Of(all); len(all) > 0 && !names[c.Name] {
			t.Fatalf("a class %q", c.Name)
		}
		_ = classify.Window(rs, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 3)
	})
}
