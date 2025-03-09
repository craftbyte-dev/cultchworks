package units

import (
	"fmt"
	"strings"
)

// System is a set of units results are written in.
type System struct {
	Name string
	// Height is for tides, depths and ropes; Shell for a shell's length.
	Height, Shell string
	Mass, Heavy   string // a bag or a sample, and a harvest
	Animal        string // one shellfish: g or oz
	Temperature   string
	Volume        string // a tank, or a bushel of oysters
	Flow, Speed   string
	Area          string
	// HeightDecimals is how finely a height is written.
	HeightDecimals int
}

var (
	// Metric is the system results are written in unless asked otherwise.
	Metric = System{Name: "metric", Height: "m", Shell: "mm", Mass: "kg", Heavy: "t", Animal: "g", Temperature: "C",
		Volume: "l", Flow: "l/min", Speed: "m/s", Area: "m2", HeightDecimals: 2}
	// US writes feet, inches, pounds, short tons, Fahrenheit, gallons and knots.
	US = System{Name: "us", Height: "ft", Shell: "in", Mass: "lb", Heavy: "short tons", Animal: "oz", Temperature: "F",
		Volume: "gal", Flow: "gpm", Speed: "kn", Area: "ft2", HeightDecimals: 1}
)

// SystemNamed finds a system by name; an empty name is metric.
func SystemNamed(name string) (System, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "metric", "si":
		return Metric, nil
	case "us", "imperial":
		return US, nil
	}
	return System{}, fmt.Errorf("no unit system %q: metric or us", name)
}

// Write writes a base value of a kind in the system's unit for it.
func (s System) Write(v float64, kind Kind, decimals int) string {
	unit := s.unit(kind)
	w, err := To(v, kind, unit)
	if err != nil {
		// every unit a system names is a unit of its kind; a test holds it so
		panic(err)
	}
	return Number(w, decimals) + " " + unit
}

func (s System) unit(kind Kind) string {
	switch kind {
	case Length:
		return s.Height
	case Mass:
		return s.Mass
	case Temperature:
		return s.Temperature
	case Volume:
		return s.Volume
	case Flow:
		return s.Flow
	case Speed:
		return s.Speed
	case Area:
		return s.Area
	case Duration:
		return "h"
	}
	panic(fmt.Sprintf("no unit for %s", kind))
}

// Unit is the unit the system writes a kind in.
func (s System) Unit(kind Kind) string { return s.unit(kind) }

// Depth writes a tide height or a depth.
func (s System) Depth(v float64) string { return s.Write(v, Length, s.HeightDecimals) }

// ShellLength writes the length of a shell, in mm or inches.
func (s System) ShellLength(v float64) string {
	w, _ := To(v, Length, s.Shell)
	if s.Shell == "mm" {
		return Number(w, 0) + " mm"
	}
	return Number(w, 2) + " in"
}

// Each writes the weight of one animal, given in kg, as grams or ounces.
func (s System) Each(kg float64) string {
	w, _ := To(kg, Mass, s.Animal)
	if s.Animal == "g" {
		return Number(w, 0) + " g"
	}
	return Number(w, 1) + " oz"
}

// Tonnage writes a harvest in tonnes or short tons.
func (s System) Tonnage(kg float64, decimals int) string {
	w, _ := To(kg, Mass, s.Heavy)
	return Number(w, decimals) + " " + s.Heavy
}

// Degrees writes a difference of temperature, which has no offset.
func (s System) Degrees(delta float64, decimals int) string {
	if s.Temperature == "F" {
		return Number(delta*1.8, decimals) + " F"
	}
	return Number(delta, decimals) + " C"
}

// Hours writes a duration as hours, or as days and hours once it passes two days.
func Hours(h float64) string {
	if h < 48 {
		return Number(h, 1) + " h"
	}
	days := int(h / 24)
	rest := h - float64(days)*24
	if rest < 0.05 {
		return fmt.Sprintf("%d days", days)
	}
	return fmt.Sprintf("%d days %s h", days, Number(rest, 1))
}
