package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/units"
)

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(b)) }

func TestParse(t *testing.T) {
	for _, c := range []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"2.4 m", units.Length, 2.4},
		{"85mm", units.Length, 0.085},
		{"3 ft", units.Length, 0.9144},
		{"2 fathoms", units.Length, 3.6576},
		{"85 g", units.Mass, 0.085},
		{"1.5 t", units.Mass, 1500},
		{"2 short tons", units.Mass, 1814.36948},
		{"12 C", units.Temperature, 12},
		{"53.6 °F", units.Temperature, 12},
		{"-1.8C", units.Temperature, -1.8},
		{"42 h", units.Duration, 42},
		{"2 days", units.Duration, 48},
		{"90 min", units.Duration, 1.5},
		{"1 bushel", units.Volume, 0.0352390702},
		{"500 L", units.Volume, 0.5},
		{"3 m3/h", units.Flow, 50},
		{"1.5 kn", units.Speed, 0.7716666666666666},
		{"2 ha", units.Area, 20000},
		{"1e2 g", units.Mass, 0.1},
		{".5 m", units.Length, 0.5},
		{" +4   m ", units.Length, 4},
	} {
		got, err := units.Parse(c.text, c.kind)
		if err != nil || !near(got, c.want) {
			t.Errorf("%q: %v %v, want %v", c.text, got, err, c.want)
		}
	}
}

func TestParseRefusals(t *testing.T) {
	for _, c := range []struct {
		text string
		kind units.Kind
		want string
	}{
		{"", units.Length, "give a number"},
		{"m", units.Length, "give a number"},
		{"2.4", units.Length, "needs a unit of length"},
		{"2 kg", units.Length, "kg is not a unit of length"},
		{"3 tons", units.Mass, "tonnes or short tons"},
		{"12 K", units.Temperature, "C or F"},
		{"1e13 m", units.Length, "too large"},
		{"2 knots", units.Length, "not a unit of length"},
		{"1.2.3 m", units.Length, "not a unit"},
		{"-.e m", units.Length, "give a number"},
	} {
		_, err := units.Parse(c.text, c.kind)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.text, err, c.want)
		}
	}
}

func TestAnExponentNeedsDigits(t *testing.T) {
	// "2 em" is not 2e and then "m": the e belongs to the unit, which is no unit.
	if _, err := units.Parse("2em", units.Length); err == nil || !strings.Contains(err.Error(), "em is not") {
		t.Errorf("%v", err)
	}
	if v, err := units.Parse("2e1 m", units.Length); err != nil || v != 20 {
		t.Errorf("%v %v", v, err)
	}
}

func TestToReversesParse(t *testing.T) {
	for _, kind := range []units.Kind{units.Length, units.Mass, units.Duration, units.Volume, units.Flow,
		units.Speed, units.Area, units.Temperature} {
		for _, name := range units.Names(kind) {
			v, err := units.Parse("7.25 "+name, kind)
			if err != nil {
				t.Fatalf("%s %s: %v", kind, name, err)
			}
			back, err := units.To(v, kind, name)
			if err != nil || !near(back, 7.25) {
				t.Errorf("%s %s: back to %v %v", kind, name, back, err)
			}
		}
	}
	if _, err := units.To(1, units.Length, "kn"); err == nil {
		t.Error("a knot is no length")
	}
	if _, err := units.To(1, units.Temperature, "K"); err == nil {
		t.Error("kelvin is not read")
	}
}

func TestKindNamesAndNumbers(t *testing.T) {
	if units.Flow.String() != "flow" || units.Kind(99).String() != "kind 99" {
		t.Error("kind names")
	}
	for v, want := range map[float64]string{-0.0004: "0.000", 1.23456: "1.235", -2.5: "-2.500"} {
		if got := units.Number(v, 3); got != want {
			t.Errorf("%v: %q", v, got)
		}
	}
	if got := units.Number(-0.4, 0); got != "0" {
		t.Errorf("%q", got)
	}
}
