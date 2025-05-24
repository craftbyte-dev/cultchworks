package sealog_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/sealog"
)

// FuzzRead reads any text as a sea temperature log. Each month's mean lies between its
// coldest and warmest reading, and no gap is shorter than asked.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/bay3-temps.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("time,temp_f\n2024-01-01 00:00,47\n2024-03-01 00:00,50\n")
	f.Add("time,temp\n2024-01-01 00:00,8 C\n2024-01-01 00:00,9\n")
	f.Fuzz(func(t *testing.T, text string) {
		log, err := sealog.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for _, m := range sealog.Months(log, 10, 6) {
			if m.Mean < m.Lo-1e-9 || m.Mean > m.Hi+1e-9 || m.DegreeDays < 0 {
				t.Fatalf("%+v", m)
			}
		}
		for _, g := range sealog.Gaps(log, 12) {
			if g.Hours() <= 12 {
				t.Fatalf("a gap of %v h", g.Hours())
			}
		}
		_ = sealog.Daily(log)
	})
}
