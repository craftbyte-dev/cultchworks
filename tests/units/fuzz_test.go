package units_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/units"
)

// FuzzParse reads any text as a quantity of every kind: what it reads is a finite number,
// and writing it back in each system reads to near the same wherever the number written
// is one Parse takes: no larger than Largest.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"12mm", "3 fathoms", "5C", "41 F", "2.5 h", "200L", "45l/min", "1kn", "12m2", "0.3t", "1e309 m", "nan kg", "-0 C", "1e12 C", "1e12 m", "-1e12 F"} {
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
			if k == units.Duration {
				continue
			}
			for _, sys := range []units.System{units.Metric, units.US} {
				written := sys.Write(v, k, 12)
				if n, _ := strconv.ParseFloat(strings.Fields(written)[0], 64); math.Abs(n) > units.Largest {
					// Too large to write back: Parse must say so, not read something else.
					if _, err := units.Parse(written, k); err == nil || !strings.Contains(err.Error(), "too large") {
						t.Fatalf("%q as %s wrote as %q and read back, %v", text, k, written, err)
					}
					continue
				}
				back, err := units.Parse(written, k)
				if err != nil || math.Abs(back-v) > 1e-6*math.Max(1, math.Abs(v)) {
					t.Fatalf("%q as %s: %v wrote as %q and read %v, %v", text, k, v, written, back, err)
				}
			}
		}
	})
}
