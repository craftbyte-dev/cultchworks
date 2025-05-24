package bloom_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/bloom"
)

// FuzzRead reads any text as algae counts. What it reads must be in date order, and each
// episode made from it must start no later than it ends and peak over its trigger.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/phyto-counts.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("date,area,genus,cells\n2025-05-01,A,Dinophysis,300\n2025-04-01,A,dinophysis,90\n")
	f.Add("date,area,genus,cells\n2025-05-01,A,Alexandrium,-0\n2025-05-01,,Alexandrium,Inf\n")
	f.Fuzz(func(t *testing.T, text string) {
		cs, err := bloom.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for i, c := range cs {
			if !(c.Cells >= 0) {
				t.Fatalf("a count of %v", c.Cells)
			}
			if i > 0 && c.Day.Before(cs[i-1].Day) {
				t.Fatalf("out of order at %d", i)
			}
		}
		for _, e := range bloom.Episodes(cs) {
			if e.To.Before(e.From) || e.Samples < 1 || !e.Peak.Over() {
				t.Fatalf("%+v", e)
			}
		}
	})
}
