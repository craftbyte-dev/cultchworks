package species_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/species"
)

func TestFind(t *testing.T) {
	for _, name := range []string{"pacific", "Pacific oyster", "  magallana   GIGAS ", "blue mussel"} {
		if _, err := species.Find(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
	if _, err := species.Find("whelk"); err == nil || !strings.Contains(err.Error(), "eastern, manila, mussel, native, pacific") {
		t.Errorf("%v", err)
	}
}

func TestEverySpeciesHoldsTogether(t *testing.T) {
	for _, s := range species.All() {
		if !(s.Low < s.Best && s.Best < s.High) || !(s.SalinityLow < s.SalinityHigh) || !(s.Market < s.LInf) ||
			!(s.K > 0 && s.K < 2) || !(s.Depurate >= s.Low-4 && s.Depurate < s.Best) {
			t.Errorf("%s does not hold together: %+v", s.Key, s)
		}
		for i := 1; i < len(s.Grades); i++ {
			if !(s.Grades[i].Min < s.Grades[i-1].Min) {
				t.Errorf("%s grades out of order", s.Key)
			}
		}
		// A market animal weighs what a buyer expects of the group.
		w := s.Weight(s.Market)
		want := map[species.Group][2]float64{species.Oyster: {50, 80}, species.Mussel: {8, 14}, species.Clam: {6, 12}}[s.Group]
		if w < want[0] || w > want[1] {
			t.Errorf("%s weighs %v g at %v mm", s.Key, w, s.Market)
		}
		if math.Abs(s.Length(s.Weight(63))-63) > 1e-9 {
			t.Errorf("%s length and weight do not invert", s.Key)
		}
	}
}

func TestGradeOf(t *testing.T) {
	p, _ := species.Find("pacific")
	for g, want := range map[float64]string{150: "1", 110: "1", 109.9: "2", 70: "3", 50: "4"} {
		if gr, ok := p.GradeOf(g); !ok || gr.Name != want {
			t.Errorf("%v g: %v %v, want %s", g, gr, ok, want)
		}
	}
	if _, ok := p.GradeOf(49); ok {
		t.Error("49 g is under every grade")
	}
	m, _ := species.Find("mussel")
	if _, ok := m.GradeOf(500); ok {
		t.Error("a mussel sells by length")
	}
}

func TestRate(t *testing.T) {
	p, _ := species.Find("pacific")
	for c, want := range map[float64]float64{8: 0, 14: 0.5, 20: 1, 25: 0.5, 30: 0, 35: 0, -2: 0} {
		if got := p.Rate(c); math.Abs(got-want) > 1e-12 {
			t.Errorf("%v C: %v, want %v", c, got, want)
		}
	}
	if p.Rate(math.NaN()) != 0 {
		t.Error("NaN grows")
	}
}
