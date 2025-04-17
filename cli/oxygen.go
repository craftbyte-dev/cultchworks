package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/cultchworks/oxygen"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("oxygen", command{
		about: "the oxygen water holds at its temperature and salt, a reading's share of it, and the stock a flow keeps breathing",
		usage: "cultchworks oxygen --temp T --salinity S [--measured MG/L | --percent P] [--altitude H | --pressure HPA]\n" +
			"       [--species S --stock MASS --flow FLOW] [--least MG/L] [--format F] [--units U]",
		example: "cultchworks oxygen --temp 11C --salinity 31 --species pacific --stock 600kg --flow 45l/min",
		run:     oxygenCommand,
	})
}

// mgPerL reads a concentration of oxygen, mg/L, written bare or with mg/L or ppm.
func mgPerL(flag, text string) (float64, error) {
	t := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(text), " ", ""))
	t = strings.TrimSuffix(strings.TrimSuffix(t, "mg/l"), "ppm")
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || !(v >= 0 && v <= 50) {
		return 0, usagef("--%s: %q is not oxygen in mg/L", flag, text)
	}
	return v, nil
}

func oxygenCommand(c *call) error {
	fs := c.options()
	tempText := fs.String("temp", "", "the water temperature, such as 11C")
	sal := fs.Float64("salinity", math.NaN(), "the water's practical salinity")
	measuredText := fs.String("measured", "", "a meter's reading, mg/L, to give as a share of saturation")
	percent := fs.Float64("percent", math.NaN(), "a meter's reading as a percent of saturation, to give in mg/L")
	altitudeText := fs.String("altitude", "", "the height above the sea, for the air pressure")
	pressure := fs.Float64("pressure", math.NaN(), "the air pressure, hPa")
	speciesName := fs.String("species", "", "the species held in the tank")
	stockText := fs.String("stock", "", "the weight held in the tank, such as 600kg")
	flowText := fs.String("flow", "", "the fresh water flowing in, such as 45l/min")
	leastText := fs.String("least", "5", "the least oxygen the tank must hold, mg/L")
	f := formFlags(fs)
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	if *tempText == "" {
		return usagef("give --temp")
	}
	temp, err := units.Parse(*tempText, units.Temperature)
	if err != nil || !(temp >= -2 && temp <= 40) {
		return usagef("--temp: %q is not a water temperature", *tempText)
	}
	if !(*sal >= 0 && *sal <= 45) {
		return usagef("--salinity: give the practical salinity, 0 to 45")
	}
	if *measuredText != "" && !math.IsNaN(*percent) {
		return usagef("give --measured or --percent, not both")
	}
	if *altitudeText != "" && !math.IsNaN(*pressure) {
		return usagef("give --altitude or --pressure, not both")
	}
	atm := 1.0
	if *altitudeText != "" {
		h, err := units.Parse(*altitudeText, units.Length)
		if err != nil || !(h >= -100 && h <= 5000) {
			return usagef("--altitude: %q is not a height from -100 to 5000 m", *altitudeText)
		}
		atm = oxygen.Atmospheres(h)
	}
	if !math.IsNaN(*pressure) {
		if !(*pressure >= 500 && *pressure <= 1100) {
			return usagef("--pressure: give the air pressure in hPa, 500 to 1100")
		}
		atm = *pressure / oxygen.Hectopascals
	}
	least, err := mgPerL("least", *leastText)
	if err != nil {
		return err
	}
	sat := oxygen.Saturation(temp, *sal, atm)
	u := f.units
	t := table{columns: []string{"figure", "value"}}
	doc := map[string]any{"temp_c": temp, "salinity": *sal, "atm": fixed(atm, 4), "saturation_mg_l": fixed(sat, 3)}
	var findings []string
	t.add("saturation", num(sat, 2)+" mg/L")
	reading := math.NaN()
	switch {
	case *measuredText != "":
		if reading, err = mgPerL("measured", *measuredText); err != nil {
			return err
		}
		t.add("measured", fmt.Sprintf("%s mg/L, %s of saturation", num(reading, 2), pct(reading/sat, 0)))
		doc["measured_mg_l"], doc["measured_percent"] = reading, fixed(reading/sat*100, 1)
	case !math.IsNaN(*percent):
		if !(*percent >= 0 && *percent <= 300) {
			return usagef("--percent: give a share of saturation, 0 to 300")
		}
		reading = *percent / 100 * sat
		t.add("measured", fmt.Sprintf("%s mg/L, %s of saturation", num(reading, 2), num(*percent, 0)+"%"))
		doc["measured_mg_l"], doc["measured_percent"] = fixed(reading, 3), *percent
	}
	if !math.IsNaN(reading) && reading < least {
		findings = append(findings, fmt.Sprintf("the water holds %s mg/L, under the %s mg/L the stock needs",
			num(reading, 2), num(least, 1)))
	}
	if least >= sat {
		findings = append(findings, fmt.Sprintf("saturated water holds only %s mg/L, under the %s mg/L asked for",
			num(sat, 2), num(least, 1)))
	}
	stocked := *speciesName != "" || *stockText != "" || *flowText != ""
	if stocked {
		if *speciesName == "" || *stockText == "" || *flowText == "" {
			return usagef("a tank needs --species, --stock and --flow together")
		}
		s, err := species.Find(*speciesName)
		if err != nil {
			return usagef("--species: %v", err)
		}
		kg, err := quantity("stock", *stockText, units.Mass)
		if err != nil {
			return err
		}
		lpm, err := quantity("flow", *flowText, units.Flow)
		if err != nil {
			return err
		}
		demand := oxygen.Demand(s.Group, kg, temp)
		steady := oxygen.Steady(lpm, sat, demand)
		most := oxygen.MostStock(s.Group, temp, lpm, sat, least)
		t.add("the stock takes", num(demand/1000, 1)+" g an hour")
		t.add("the flow brings", num(oxygen.Supply(lpm, sat, least)/1000, 1)+" g an hour above "+num(least, 1)+" mg/L")
		t.add("the tank settles at", num(math.Max(steady, 0), 2)+" mg/L")
		t.add("the flow keeps", "at most "+u.Write(most, units.Mass, 0)+" of "+s.Name)
		doc["demand_g_h"], doc["steady_mg_l"], doc["most_kg"] = fixed(demand/1000, 3), fixed(math.Max(steady, 0), 3),
			fixed(most, 1)
		if steady < least {
			findings = append(findings, fmt.Sprintf("%s of %s takes more than the flow brings: the tank falls to "+
				"%s mg/L; hold at most %s or run more water", u.Write(kg, units.Mass, 0), s.Name,
				num(math.Max(steady, 0), 2), u.Write(most, units.Mass, 0)))
		}
	}
	if f.json() {
		doc["findings"] = listOf(findings...)
		return emit(c.out, doc, findings)
	}
	t.say("At %s, salinity %s and %s atm.", u.Write(temp, units.Temperature, 1), num(*sal, 1), num(atm, 3))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
