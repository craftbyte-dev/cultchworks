// Package units reads and writes the quantities a shellfish farm works in.
//
// Each quantity is held in one base unit: metres for heights, depths and shell lengths,
// kilograms, degrees Celsius, hours, cubic metres, litres a minute of water, metres a
// second of current, and square metres. Readers go through Parse, so a quantity without a
// unit, or with one of the wrong kind, is refused the same way everywhere.
//
// A knot is a speed and never a length here, and a bare "ton" is refused: oyster growers
// buy in tonnes and sell to markets that think in short tons.
package units

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Kind is what a quantity measures.
type Kind int

// The kinds of quantity read.
const (
	Length Kind = iota
	Mass
	Temperature
	Duration
	Volume
	Flow
	Speed
	Area
)

var kindNames = []string{"length", "mass", "temperature", "duration", "volume", "flow", "speed", "area"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("kind %d", int(k))
	}
	return kindNames[k]
}

// Factors to the base units.
const (
	Foot      = 0.3048
	Inch      = 0.0254
	Fathom    = 6 * Foot
	Pound     = 0.45359237
	Ounce     = Pound / 16
	ShortTon  = 2000 * Pound
	USGallon  = 3.785411784e-3
	Knot      = 1852.0 / 3600
	Bushel    = 35.2390702e-3 // a US bushel, in cubic metres
	CubicFoot = Foot * Foot * Foot
)

var factors = map[Kind]map[string]float64{
	Length: {"m": 1, "metre": 1, "metres": 1, "meter": 1, "meters": 1, "cm": 0.01, "mm": 0.001,
		"ft": Foot, "foot": Foot, "feet": Foot, "in": Inch, "inch": Inch, "inches": Inch,
		"fathom": Fathom, "fathoms": Fathom, "km": 1000},
	Mass: {"kg": 1, "g": 0.001, "t": 1000, "tonne": 1000, "tonnes": 1000, "lb": Pound, "lbs": Pound,
		"oz": Ounce, "short ton": ShortTon, "short tons": ShortTon},
	Duration: {"h": 1, "hr": 1, "hour": 1, "hours": 1, "min": 1.0 / 60, "minute": 1.0 / 60,
		"minutes": 1.0 / 60, "s": 1.0 / 3600, "d": 24, "day": 24, "days": 24, "wk": 168,
		"week": 168, "weeks": 168},
	Volume: {"m3": 1, "l": 0.001, "litre": 0.001, "litres": 0.001, "liter": 0.001, "liters": 0.001,
		"ml": 1e-6, "gal": USGallon, "gallon": USGallon, "gallons": USGallon, "bu": Bushel,
		"bushel": Bushel, "bushels": Bushel, "ft3": CubicFoot},
	Flow:  {"l/min": 1, "l/h": 1.0 / 60, "l/s": 60, "m3/h": 1000.0 / 60, "gpm": USGallon * 1000},
	Speed: {"m/s": 1, "cm/s": 0.01, "kn": Knot, "knot": Knot, "knots": Knot, "km/h": 1 / 3.6, "ft/s": Foot},
	Area: {"m2": 1, "ha": 1e4, "hectare": 1e4, "hectares": 1e4, "ft2": Foot * Foot,
		"acre": 4046.8564224, "acres": 4046.8564224},
}

// Largest is the largest number a quantity may be written with.
const Largest = 1e12

// Parse reads a number and its unit, such as "2.4 m", "85 g" or "12 C", into the kind's
// base unit.
func Parse(text string, kind Kind) (float64, error) {
	s := strings.TrimSpace(text)
	end := numberEnd(s)
	if end == 0 {
		return 0, fmt.Errorf("%q is not a %s: give a number and its unit", text, kind)
	}
	v, err := strconv.ParseFloat(s[:end], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a number", s[:end])
	}
	if math.Abs(v) > Largest {
		return 0, fmt.Errorf("%q is too large for a %s", text, kind)
	}
	unit := strings.ToLower(strings.Join(strings.Fields(s[end:]), " "))
	if unit == "" {
		return 0, fmt.Errorf("%q needs a unit of %s: %s", text, kind, strings.Join(Names(kind), ", "))
	}
	if kind == Temperature {
		return celsius(v, unit, text)
	}
	if unit == "ton" || unit == "tons" {
		return 0, fmt.Errorf("%q: say tonnes or short tons", text)
	}
	f, ok := factors[kind][unit]
	if !ok {
		return 0, fmt.Errorf("%q: %s is not a unit of %s; use %s", text, unit, kind, strings.Join(Names(kind), ", "))
	}
	return v * f, nil
}

// numberEnd finds where the number at the start of s ends: an optional sign, digits with
// at most one point, and an exponent only where digits follow it.
func numberEnd(s string) int {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits, point := 0, false
	for i < len(s) {
		switch {
		case s[i] >= '0' && s[i] <= '9':
			digits++
		case s[i] == '.' && !point:
			point = true
		default:
			goto exponent
		}
		i++
	}
exponent:
	if digits == 0 {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && unicode.IsDigit(rune(s[k])) {
			k++
		}
		if k > j {
			i = k
		}
	}
	return i
}

func celsius(v float64, unit, text string) (float64, error) {
	switch strings.TrimPrefix(unit, "°") {
	case "c":
		return v, nil
	case "f":
		return (v - 32) / 1.8, nil
	}
	return 0, fmt.Errorf("%q: a temperature is in C or F", text)
}

// Names lists the units of a kind, sorted.
func Names(kind Kind) []string {
	if kind == Temperature {
		return []string{"C", "F"}
	}
	out := make([]string, 0, len(factors[kind]))
	for n := range factors[kind] {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// To writes a base value in a named unit.
func To(v float64, kind Kind, unit string) (float64, error) {
	u := strings.ToLower(unit)
	if kind == Temperature {
		switch u {
		case "c":
			return v, nil
		case "f":
			return v*1.8 + 32, nil
		}
		return 0, fmt.Errorf("%s is not a unit of temperature", unit)
	}
	f, ok := factors[kind][u]
	if !ok {
		return 0, fmt.Errorf("%s is not a unit of %s", unit, kind)
	}
	return v / f, nil
}

// Number writes a value to a number of decimals, never as "-0".
func Number(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}
