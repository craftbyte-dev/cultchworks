package units_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/units"
)

func TestSystemsWriteEveryKind(t *testing.T) {
	for _, s := range []units.System{units.Metric, units.US} {
		for _, k := range []units.Kind{units.Length, units.Mass, units.Temperature, units.Duration, units.Volume,
			units.Flow, units.Speed, units.Area} {
			if w := s.Write(1, k, 2); !strings.HasSuffix(w, " "+s.Unit(k)) {
				t.Errorf("%s %s: %q", s.Name, k, w)
			}
		}
	}
}

func TestWritingFigures(t *testing.T) {
	m, us := units.Metric, units.US
	for got, want := range map[string]string{
		m.Depth(3.456):                     "3.46 m",
		us.Depth(3.048):                    "10.0 ft",
		m.ShellLength(0.0784):              "78 mm",
		us.ShellLength(0.0762):             "3.00 in",
		m.Tonnage(12500, 1):                "12.5 t",
		us.Tonnage(907.18474, 2):           "1.00 short tons",
		m.Degrees(2, 1):                    "2.0 C",
		us.Degrees(2, 1):                   "3.6 F",
		us.Write(10, units.Temperature, 0): "50 F",
		us.Write(1, units.Speed, 2):        "1.94 kn",
		m.Write(50, units.Flow, 0):         "50 l/min",
		units.Hours(42):                    "42.0 h",
		units.Hours(72):                    "3 days",
		units.Hours(78.5):                  "3 days 6.5 h",
	} {
		if got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

func TestSystemNamed(t *testing.T) {
	for name, want := range map[string]string{"": "metric", "SI": "metric", " us ": "us", "imperial": "us"} {
		if s, err := units.SystemNamed(name); err != nil || s.Name != want {
			t.Errorf("%q: %v %v", name, s.Name, err)
		}
	}
	if _, err := units.SystemNamed("cubits"); err == nil || !strings.Contains(err.Error(), "metric or us") {
		t.Errorf("%v", err)
	}
}

func TestAKindWithNoUnitPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	units.Metric.Write(1, units.Kind(42), 0)
}

func TestEachAnimal(t *testing.T) {
	if got := units.Metric.Each(0.0712); got != "71 g" {
		t.Errorf("%q", got)
	}
	if got := units.US.Each(0.0712); got != "2.5 oz" {
		t.Errorf("%q", got)
	}
}
