// Package sealog reads the temperature loggers a farm leaves on the seabed or the
// trestles, and sums what they record month by month.
//
// A log is a CSV of a time and a temperature. The temperature column is named temp_c or
// temp_f, or temp with the unit in the cells. Times are local, written like
// 2024-07-06 06:00, and must run forwards.
package sealog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/units"
)

// Reading is one logged temperature.
type Reading struct {
	At time.Time
	C  float64
}

// MaxReadings is the most a log may hold: a reading a minute for a year and more.
const MaxReadings = 600000

// TimeLayout is how a log writes its times.
const TimeLayout = "2006-01-02 15:04"

// Read reads a log.
func Read(r io.Reader) ([]Reading, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the log is empty")
	}
	if err != nil {
		return nil, err
	}
	timeAt, tempAt, unit := -1, -1, ""
	for i, h := range head {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "time":
			timeAt = i
		case "temp_c":
			tempAt, unit = i, "C"
		case "temp_f":
			tempAt, unit = i, "F"
		case "temp":
			tempAt, unit = i, ""
		}
	}
	if timeAt < 0 || tempAt < 0 {
		return nil, errors.New("the log needs a time column and a temp_c, temp_f or temp column")
	}
	var out []Reading
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		if timeAt >= len(rec) || tempAt >= len(rec) {
			return nil, fmt.Errorf("line %d: the row is short", line)
		}
		at, err := time.Parse(TimeLayout, strings.TrimSpace(rec[timeAt]))
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a time like 2024-07-06 06:00", line, rec[timeAt])
		}
		cell := strings.TrimSpace(rec[tempAt])
		var c float64
		if unit == "" {
			c, err = units.Parse(cell, units.Temperature)
		} else {
			c, err = units.Parse(cell+" "+unit, units.Temperature)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a temperature", line, cell)
		}
		if !(c >= -3 && c <= 40) {
			return nil, fmt.Errorf("line %d: %s C is not the sea", line, strconv.FormatFloat(c, 'f', 1, 64))
		}
		if n := len(out); n > 0 && !at.After(out[n-1].At) {
			return nil, fmt.Errorf("line %d: %s does not come after %s", line, at.Format(TimeLayout), out[n-1].At.Format(TimeLayout))
		}
		if len(out) == MaxReadings {
			return nil, fmt.Errorf("the log has more than %d readings", MaxReadings)
		}
		out = append(out, Reading{At: at, C: c})
	}
	if len(out) == 0 {
		return nil, errors.New("the log has a heading but no readings")
	}
	return out, nil
}

// Month is one calendar month of a log.
type Month struct {
	Start        time.Time
	Mean, Lo, Hi float64
	Readings     int
	Hours        float64 // the hours the readings cover
	DegreeDays   float64 // above a base, over the hours covered
}

// Months sums a log by calendar month, the readings standing for the time until the next
// one; a reading followed by a gap longer than gap stands for no more than gap, and the
// last stands for as long as the one before it.
func Months(log []Reading, base, gap float64) []Month {
	var out []Month
	for i, r := range log {
		var span float64
		switch {
		case i+1 < len(log):
			span = math.Min(log[i+1].At.Sub(r.At).Hours(), gap)
		case i > 0:
			span = math.Min(r.At.Sub(log[i-1].At).Hours(), gap)
		default:
			span = math.Min(1, gap)
		}
		start := time.Date(r.At.Year(), r.At.Month(), 1, 0, 0, 0, 0, time.UTC)
		if n := len(out); n == 0 || !out[n-1].Start.Equal(start) {
			out = append(out, Month{Start: start, Lo: r.C, Hi: r.C})
		}
		m := &out[len(out)-1]
		m.Readings++
		m.Mean += r.C * span
		m.Hours += span
		m.Lo, m.Hi = math.Min(m.Lo, r.C), math.Max(m.Hi, r.C)
		m.DegreeDays += math.Max(r.C-base, 0) * span / 24
	}
	for i := range out {
		if out[i].Hours > 0 {
			out[i].Mean /= out[i].Hours
		}
	}
	return out
}

// Gap is a stretch the log holds no reading for.
type Gap struct {
	From, To time.Time
}

// Hours is the gap's length.
func (g Gap) Hours() float64 { return g.To.Sub(g.From).Hours() }

// Gaps lists the stretches between readings longer than a number of hours.
func Gaps(log []Reading, longer float64) []Gap {
	var out []Gap
	for i := 1; i < len(log); i++ {
		if log[i].At.Sub(log[i-1].At).Hours() > longer {
			out = append(out, Gap{log[i-1].At, log[i].At})
		}
	}
	return out
}

// Daily is the mean of each day's readings, keyed by the day at midnight.
func Daily(log []Reading) map[time.Time]float64 {
	sum, n := map[time.Time]float64{}, map[time.Time]int{}
	for _, r := range log {
		key := time.Date(r.At.Year(), r.At.Month(), r.At.Day(), 0, 0, 0, 0, time.UTC)
		sum[key] += r.C
		n[key]++
	}
	for k := range sum {
		sum[k] /= float64(n[k])
	}
	return sum
}
