package closure_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/closure"
)

// FuzzRead reads any text as a rain log. The closures made from it must not overlap, and
// the hours they fill of a span must fit in it.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/creek-rain.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("time,mm\n2025-01-01 00:00,12\n2025-01-01 01:00,9\n2025-01-03 01:00,30\n")
	f.Add("mm,time\n1,2025-01-01 00:00\n1,2025-01-01 00:00\n")
	f.Fuzz(func(t *testing.T, text string) {
		log, err := closure.Read(strings.NewReader(text))
		if err != nil || len(log) == 0 {
			return
		}
		rule := closure.Rule{Trigger: 15, Within: 24 * time.Hour, Close: 48 * time.Hour}
		cs := closure.Closures(log, rule)
		for i, c := range cs {
			if !c.To.After(c.From) || (i > 0 && !c.From.After(cs[i-1].To)) {
				t.Fatalf("closure %d: %+v after %+v", i, c, cs[max(i-1, 0)])
			}
			if c.Peak < rule.Trigger {
				t.Fatalf("a closure peaking at %v mm", c.Peak)
			}
		}
		from, to := log[0].At, log[len(log)-1].At.Add(time.Hour)
		if h, span := closure.Within(cs, from, to), to.Sub(from).Hours(); !(h >= 0 && h <= span) {
			t.Fatalf("%v hours closed in %v", h, span)
		}
	})
}
