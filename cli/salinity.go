package cli

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/cultchworks/salinity"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("salinity", command{
		about: "work practical salinity out of a probe's conductivity (PSS-78), or the reverse, or over a whole probe log",
		usage: "cultchworks salinity --conductivity C --temp T [--depth D] [--units U]\n" +
			"       cultchworks salinity --salinity S --temp T [--depth D] [--units U]\n" +
			"       cultchworks salinity PROBE-LOG.csv [--depth D] [--format F]",
		example: "cultchworks salinity --conductivity 34.02mS/cm --temp 10.2C --depth 0.5m",
		run:     salinityCommand,
	})
}

// probeRow is a probe log reading with the salinity worked out.
type probeRow struct {
	at, temp string
	ms, s    float64
}

// readProbe reads a CSV of time, temp and conductivity, keeping the time as written.
func readProbe(path string) ([]probeRow, []float64, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer fh.Close()
	cr := csv.NewReader(withoutBOM(fh))
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, nil, fmt.Errorf("%s: the probe log is empty", path)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"time", "temp", "conductivity"} {
		if _, ok := col[need]; !ok {
			return nil, nil, fmt.Errorf("%s: the probe log has no %s column", path, need)
		}
	}
	var rows []probeRow
	var temps []float64
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		line, _ := cr.FieldPos(0)
		if col["time"] >= len(rec) || col["temp"] >= len(rec) || col["conductivity"] >= len(rec) {
			return nil, nil, fmt.Errorf("%s: line %d: the row is short", path, line)
		}
		temp, err := strconv.ParseFloat(strings.TrimSpace(rec[col["temp"]]), 64)
		if err != nil || math.IsNaN(temp) || math.IsInf(temp, 0) {
			return nil, nil, fmt.Errorf("%s: line %d: %q is not a temperature in C", path, line, rec[col["temp"]])
		}
		ms, err := salinity.ParseConductivity(rec[col["conductivity"]])
		if err != nil {
			return nil, nil, fmt.Errorf("%s: line %d: %v", path, line, err)
		}
		if len(rows) == 1000000 {
			return nil, nil, fmt.Errorf("%s: the probe log has more than a million readings", path)
		}
		rows = append(rows, probeRow{at: strings.TrimSpace(rec[col["time"]]), temp: strings.TrimSpace(rec[col["temp"]]),
			ms: ms})
		temps = append(temps, temp)
	}
	if len(rows) == 0 {
		return nil, nil, errors.New(path + ": the probe log has a heading but no readings")
	}
	return rows, temps, nil
}

func salinityCommand(c *call) error {
	fs := c.options()
	condText := fs.String("conductivity", "", "the conductivity the probe reads, such as 34.02mS/cm")
	sal := fs.Float64("salinity", math.NaN(), "a practical salinity, to give the conductivity a probe should read")
	tempText := fs.String("temp", "", "the water temperature, such as 10.2C")
	depthText := fs.String("depth", "0m", "how deep the probe sits; a metre of seawater is near enough a decibar")
	f := formFlags(fs)
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if err := f.ready(); err != nil {
		return err
	}
	depth, err := units.Parse(*depthText, units.Length)
	if err != nil || !(depth >= 0 && depth <= 1000) {
		return usagef("--depth: %q is not a depth from 0 to 1000 m", *depthText)
	}
	if len(words) > 1 {
		return usagef("give at most one probe log")
	}
	if len(words) == 1 {
		if *condText != "" || !math.IsNaN(*sal) || *tempText != "" {
			return usagef("a probe log has its own conductivity and temperature: drop --conductivity, --salinity and --temp")
		}
		return salinityLog(c, f, words[0], depth)
	}
	if (*condText == "") == math.IsNaN(*sal) {
		return usagef("give --conductivity or --salinity, one of them")
	}
	if *tempText == "" {
		return usagef("give --temp")
	}
	temp, err := units.Parse(*tempText, units.Temperature)
	if err != nil {
		return usagef("--temp: %v", err)
	}
	u := f.units
	var ms, s float64
	if *condText != "" {
		if ms, err = salinity.ParseConductivity(*condText); err != nil {
			return usagef("--conductivity: %v", err)
		}
		s = salinity.From(ms, temp, depth)
	} else {
		s = *sal
		if err := salinity.Check(s, temp); err != nil {
			return usagef("--salinity: %v", err)
		}
		ms = salinity.Conductivity(s, temp, depth)
	}
	var findings []string
	if err := salinity.Check(s, temp); err != nil {
		findings = append(findings, err.Error()+": the salinity is out of the scale's reach")
	}
	if f.json() {
		return emit(c.out, map[string]any{"conductivity_ms_cm": fixed(ms, 3), "temp_c": temp, "depth_m": depth,
			"salinity": fixed(s, 3), "findings": listOf(findings...)}, findings)
	}
	t := table{columns: []string{"conductivity", "temperature", "depth", "salinity"}}
	t.add(num(ms, 2)+" mS/cm", u.Write(temp, units.Temperature, 1), u.Depth(depth), num(s, 2))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}

func salinityLog(c *call, f *form, path string, depth float64) error {
	rows, temps, err := readProbe(path)
	if err != nil {
		return err
	}
	out := 0
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range rows {
		rows[i].s = salinity.From(rows[i].ms, temps[i], depth)
		if salinity.Check(rows[i].s, temps[i]) != nil {
			out++
		}
		lo, hi = math.Min(lo, rows[i].s), math.Max(hi, rows[i].s)
	}
	var findings []string
	if out > 0 {
		findings = append(findings, fmt.Sprintf("%s of %d lie outside the scale's reach, salinity %g to %g and %g C "+
			"to %g C", count(out, "reading"), len(rows), salinity.Lowest, salinity.Highest, salinity.Coldest,
			salinity.Warmest))
	}
	if f.json() {
		var list []map[string]any
		for _, r := range rows {
			list = append(list, map[string]any{"time": r.at, "temp": r.temp, "conductivity": r.ms, "salinity": fixed(r.s, 2)})
		}
		return emit(c.out, map[string]any{"readings": list, "findings": listOf(findings...)}, findings)
	}
	// The columns are a tank log's, so the CSV form goes straight to the cycle command.
	t := table{columns: []string{"time", "temp", "salinity"}}
	for _, r := range rows {
		t.add(r.at, r.temp, num(r.s, 1))
	}
	t.say("%s, salinity %s to %s.", count(len(rows), "reading"), num(lo, 2), num(hi, 2))
	for _, x := range findings {
		t.check("%s", x)
	}
	return f.show(c.out, t)
}
