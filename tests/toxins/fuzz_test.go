package toxins_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/toxins"
)

// FuzzRead reads any text as toxin results. What it reads must be in date order with every
// value in range, and the closures made from it must each open after they shut.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/toxin-results.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("date,area,toxin,result\n2025-01-01,A,PSP,900\n2025-01-08,A,psp,nd\n2025-01-15,A,PSP,<LOD\n")
	f.Add("date,area,toxin,result\n2025-01-01,A,ASP,NaN\n")
	f.Add("area,result,date,toxin\nA,1e400,2025-02-30,DSP\n")
	f.Fuzz(func(t *testing.T, text string) {
		rs, err := toxins.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for i, r := range rs {
			if !(r.Value >= 0 && r.Value <= r.Toxin.Limit*1000) {
				t.Fatalf("a value of %v", r.Value)
			}
			if i > 0 && r.Day.Before(rs[i-1].Day) {
				t.Fatalf("out of order at %d", i)
			}
		}
		cs := toxins.Closures(rs, 7*24*time.Hour)
		for _, c := range cs {
			if c.Open() && c.To.Before(c.From) {
				t.Fatalf("%s opens on %s before it shut on %s", c.Area, c.To, c.From)
			}
			if !c.Peak.Over() {
				t.Fatalf("a closure whose peak is not over: %+v", c.Peak)
			}
		}
		if len(rs) > 0 {
			_ = toxins.Shut(cs, rs[len(rs)-1].Day)
			for _, a := range toxins.Areas(rs) {
				_ = toxins.Latest(rs, a, rs[len(rs)-1].Day)
			}
		}
	})
}
