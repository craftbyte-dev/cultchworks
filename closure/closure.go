// Package closure works out when heavy rain closes a harvesting area. Rain washes what
// lies on the land into the creeks and on to the beds, so a management plan closes an
// area for a set time once the rain over a run of hours passes a trigger, and opens it
// again only when the time has run without another trigger.
package closure

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// Rain is the rain in one hour, mm, ending at the time given.
type Rain struct {
	At time.Time
	Mm float64
}

// TimeLayout is how a rain log writes its times.
const TimeLayout = "2006-01-02 15:04"

// MaxHours is the most hours a log may hold, ten years.
const MaxHours = 87700

// Read reads an hourly rain log: a CSV of time and mm, each hour after the last.
func Read(r io.Reader) ([]Rain, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the rain log is empty")
	}
	if err != nil {
		return nil, err
	}
	timeAt, mmAt := -1, -1
	for i, h := range head {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "time":
			timeAt = i
		case "mm", "rain_mm":
			mmAt = i
		}
	}
	if timeAt < 0 || mmAt < 0 {
		return nil, errors.New("the rain log needs a time column and an mm column")
	}
	var out []Rain
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		if timeAt >= len(rec) || mmAt >= len(rec) {
			return nil, fmt.Errorf("line %d: the row is short", line)
		}
		at, err := time.Parse(TimeLayout, strings.TrimSpace(rec[timeAt]))
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a time like 2025-01-26 05:00", line, rec[timeAt])
		}
		mm, err := strconv.ParseFloat(strings.TrimSpace(rec[mmAt]), 64)
		if err != nil || !(mm >= 0) || mm > 300 {
			return nil, fmt.Errorf("line %d: %q is not an hour's rain in mm", line, rec[mmAt])
		}
		if n := len(out); n > 0 && !at.After(out[n-1].At) {
			return nil, fmt.Errorf("line %d: %s does not come after %s", line, at.Format(TimeLayout), out[n-1].At.Format(TimeLayout))
		}
		if len(out) == MaxHours {
			return nil, fmt.Errorf("the rain log has more than %d hours", MaxHours)
		}
		out = append(out, Rain{At: at, Mm: mm})
	}
	if len(out) == 0 {
		return nil, errors.New("the rain log has a heading but no hours")
	}
	return out, nil
}

// Rule is a management plan's closure rule.
type Rule struct {
	Trigger float64       // mm
	Within  time.Duration // the run of hours the trigger is summed over
	Close   time.Duration // how long the area stays closed after the last trigger
}

// Closure is a stretch an area is closed.
type Closure struct {
	From, To time.Time
	// Peak is the most rain within the rule's run of hours while it was closed, and
	// PeakAt the hour it ended.
	Peak   float64
	PeakAt time.Time
}

// Hours is the closure's length.
func (c Closure) Hours() float64 { return c.To.Sub(c.From).Hours() }

// Closures lists the closures a log brings under a rule. Each hour whose run of rain
// passes the trigger closes the area from that hour until Close after it; closures that
// meet or overlap run together. Missing hours count as dry.
func Closures(log []Rain, rule Rule) []Closure {
	var out []Closure
	start := 0
	sum := 0.0
	for i, r := range log {
		sum += r.Mm
		for log[start].At.Add(rule.Within).Compare(r.At) <= 0 {
			sum -= log[start].Mm
			start++
		}
		if sum+1e-9 < rule.Trigger {
			continue
		}
		end := r.At.Add(rule.Close)
		if n := len(out); n > 0 && !r.At.After(out[n-1].To) {
			c := &out[n-1]
			if end.After(c.To) {
				c.To = end
			}
			if sum > c.Peak {
				c.Peak, c.PeakAt = sum, r.At
			}
			continue
		}
		out = append(out, Closure{From: log[i].At, To: end, Peak: sum, PeakAt: r.At})
	}
	return out
}

// Within is how many hours of the closures fall between from and to, so a share of a
// logged stretch never counts a closure running on past the end of the log.
func Within(cs []Closure, from, to time.Time) float64 {
	total := 0.0
	for _, c := range cs {
		a, b := c.From, c.To
		if a.Before(from) {
			a = from
		}
		if b.After(to) {
			b = to
		}
		if b.After(a) {
			total += b.Sub(a).Hours()
		}
	}
	return total
}

// Closed is the closure a time falls in, and false when the area is open.
func Closed(cs []Closure, t time.Time) (Closure, bool) {
	for _, c := range cs {
		if !t.Before(c.From) && t.Before(c.To) {
			return c, true
		}
	}
	return Closure{}, false
}
