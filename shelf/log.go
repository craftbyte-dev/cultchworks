package shelf

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// TimeLayout is how a logger writes its times.
const TimeLayout = "2006-01-02 15:04"

// MaxReadings is the most readings a log may hold.
const MaxReadings = 200000

// MaxSpan is the longest a log may run from its first reading to its last: a year, far
// past any consignment, and far inside the span a time.Duration can hold.
const MaxSpan = 366 * 24 * time.Hour

// ReadLog reads a logger's CSV of time and temp, each reading after the last.
func ReadLog(r io.Reader) ([]Reading, error) {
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
	at, temp := -1, -1
	for i, h := range head {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "time":
			at = i
		case "temp":
			temp = i
		}
	}
	if at < 0 || temp < 0 {
		return nil, errors.New("the log needs a time column and a temp column")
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
		if at >= len(rec) || temp >= len(rec) {
			return nil, fmt.Errorf("line %d: the row is short", line)
		}
		t, err := time.Parse(TimeLayout, strings.TrimSpace(rec[at]))
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a time like 2025-03-10 06:00", line, rec[at])
		}
		c, err := strconv.ParseFloat(strings.TrimSpace(rec[temp]), 64)
		if err != nil || !(c >= -30 && c <= 60) {
			return nil, fmt.Errorf("line %d: %q is not a temperature in C", line, rec[temp])
		}
		if n := len(out); n > 0 && !t.After(out[n-1].At) {
			return nil, fmt.Errorf("line %d: %s does not come after %s", line, t.Format(TimeLayout),
				out[n-1].At.Format(TimeLayout))
		}
		if n := len(out); n > 0 && t.Sub(out[0].At) > MaxSpan {
			return nil, fmt.Errorf("line %d: %s is more than a year after the first reading, %s", line,
				t.Format(TimeLayout), out[0].At.Format(TimeLayout))
		}
		if len(out) == MaxReadings {
			return nil, fmt.Errorf("the log has more than %d readings", MaxReadings)
		}
		out = append(out, Reading{At: t, Temp: c})
	}
	if len(out) == 0 {
		return nil, errors.New("the log has a heading but no readings")
	}
	return out, nil
}

// Outside is the hours a run of readings spent over high or under low, each reading held
// until the next and the last until the end.
func Outside(rs []Reading, end time.Time, low, high float64) (under, over float64) {
	for i, r := range rs {
		next := end
		if i+1 < len(rs) {
			next = rs[i+1].At
		}
		h := next.Sub(r.At).Hours()
		if h <= 0 {
			continue
		}
		switch {
		case r.Temp > high:
			over += h
		case r.Temp < low:
			under += h
		}
	}
	return under, over
}

// Chilled is the first reading at or under a temperature, and false if none is.
func Chilled(rs []Reading, limit float64) (Reading, bool) {
	for _, r := range rs {
		if r.Temp <= limit {
			return r, true
		}
	}
	return Reading{}, false
}
