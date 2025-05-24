package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/cultchworks/units"
)

// FuzzParse reads any text as a quantity of every kind: what it reads is a finite number,
// and writing it back in each system reads to near the same.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"12mm", "3 fathoms", "5C", "41 F", "2.5 h", "200L", "45l/min", "1kn", "12m2", "0.3t", "1e309 m", "nan kg", "-0 C"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		for k := units.Length; k <= units.Area; k++ {
			v, err := units.Parse(text, k)
			if err != nil {
				continue
			}
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("%q as %s gave %v", text, k, v)
			}
			if math.Abs(v) > 1e12 || k == units.Duration {
				continue
			}
			for _, sys := range []units.System{units.Metric, units.US} {
				back, err := units.Parse(sys.Write(v, k, 12), k)
				if err != nil || math.Abs(back-v) > 1e-6*math.Max(1, math.Abs(v)) {
					t.Fatalf("%q as %s: %v wrote as %q and read %v, %v", text, k, v, sys.Write(v, k, 12), back, err)
				}
			}
		}
	})
}
