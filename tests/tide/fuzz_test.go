package tide_test

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/tide"
)

// FuzzRead reads any text as a tide site. The curve it gives stays within its
// constituents' reach of the mean, high and low waters take turns, and a window below a
// level never rises over it.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/bay3-tide.json"); err == nil {
		f.Add(string(data))
	}
	f.Add(`{"site": "A", "z0_m": 0, "epoch": "2025-01-01 00:00", "constituents": [{"name": "m2", "amplitude_m": 0}]}`)
	f.Add(`{"site": "A", "z0_m": 1, "epoch": "2025-01-01 00:00", "constituents": [{"name": "M2", "amplitude_m": 1}, {"name": "M4", "amplitude_m": 0.9, "phase_deg": 90}]}`)
	f.Fuzz(func(t *testing.T, text string) {
		s, err := tide.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		reach := 0.0
		for _, c := range s.Constituents {
			reach += c.Amplitude
		}
		from := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
		to := from.Add(72 * time.Hour)
		for h := from; h.Before(to); h = h.Add(37 * time.Minute) {
			if z := s.Height(h); math.IsNaN(z) || math.Abs(z-s.Mean) > reach+1e-9 {
				t.Fatalf("%v m at %s, %v from a mean of %v", z, h, reach, s.Mean)
			}
		}
		turns := s.Turns(from, to)
		for i := 1; i < len(turns); i++ {
			if turns[i].High == turns[i-1].High || !turns[i].At.After(turns[i-1].At) {
				t.Fatalf("turn %d: %+v after %+v", i, turns[i], turns[i-1])
			}
		}
		level := s.Mean
		for _, w := range s.Below(from, to, level) {
			if w.To.Before(w.From) || w.Lowest > level+1e-9 {
				t.Fatalf("%+v below %v", w, level)
			}
		}
	})
}
