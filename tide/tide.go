// Package tide predicts the tide at a site from its harmonic constituents: the mean
// level and, for each constituent, an amplitude and a phase at the site's epoch, as a
// tide gauge's fit gives them. The height is the mean level plus a cosine for each.
//
// The phases are taken as they are at the epoch, with no nodal correction, so a site's
// figures should be fitted within a year or two of the days predicted. Heights are
// above chart datum.
package tide

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

// Speeds are the constituents known, degrees an hour.
var Speeds = map[string]float64{
	"M2": 28.9841042, "S2": 30.0, "N2": 28.4397295, "K2": 30.0821373,
	"K1": 15.0410686, "O1": 13.9430356, "P1": 14.9589314, "Q1": 13.3986609,
	"M4": 57.9682084, "MS4": 58.9841042, "M6": 86.9523127,
}

// Constituent is one wave of the tide at a site.
type Constituent struct {
	Name      string  `json:"name"`
	Amplitude float64 `json:"amplitude_m"`
	Phase     float64 `json:"phase_deg"`
	speed     float64 // radians an hour
}

// Site is a place the tide is predicted for.
type Site struct {
	Name         string        `json:"site"`
	Mean         float64       `json:"z0_m"`
	EpochText    string        `json:"epoch"`
	Constituents []Constituent `json:"constituents"`
	epoch        time.Time
}

// TimeLayout is how the tide writes its times.
const TimeLayout = "2006-01-02 15:04"

// Read reads a site's figures from JSON and checks them.
func Read(r io.Reader) (Site, error) {
	dec := json.NewDecoder(io.LimitReader(r, 1<<20))
	dec.DisallowUnknownFields()
	var s Site
	if err := dec.Decode(&s); err != nil {
		if errors.Is(err, io.EOF) {
			return Site{}, errors.New("the site file is empty")
		}
		return Site{}, fmt.Errorf("the site file: %v", err)
	}
	if strings.TrimSpace(s.Name) == "" {
		return Site{}, errors.New("the site has no name")
	}
	if !(s.Mean > -20 && s.Mean < 20) {
		return Site{}, fmt.Errorf("a mean level of %v m is not a tide", s.Mean)
	}
	t, err := time.Parse(TimeLayout, s.EpochText)
	if err != nil {
		return Site{}, fmt.Errorf("the epoch %q is not a time like 2025-01-01 00:00", s.EpochText)
	}
	s.epoch = t
	if len(s.Constituents) == 0 {
		return Site{}, errors.New("the site has no constituents")
	}
	seen := map[string]bool{}
	for i := range s.Constituents {
		c := &s.Constituents[i]
		c.Name = strings.ToUpper(strings.TrimSpace(c.Name))
		speed, ok := Speeds[c.Name]
		if !ok {
			return Site{}, fmt.Errorf("%q is not a constituent known here", c.Name)
		}
		if seen[c.Name] {
			return Site{}, fmt.Errorf("%s is given twice", c.Name)
		}
		seen[c.Name] = true
		if !(c.Amplitude >= 0 && c.Amplitude < 10) || !(c.Phase >= -360 && c.Phase <= 360) {
			return Site{}, fmt.Errorf("%s: an amplitude of %v m and a phase of %v degrees", c.Name, c.Amplitude, c.Phase)
		}
		c.speed = speed * math.Pi / 180
	}
	return s, nil
}

// Height is the tide at a time, m above chart datum.
func (s Site) Height(t time.Time) float64 {
	h := t.Sub(s.epoch).Hours()
	z := s.Mean
	for _, c := range s.Constituents {
		z += c.Amplitude * math.Cos(c.speed*h-c.Phase*math.Pi/180)
	}
	return z
}

// Turn is a high or a low water.
type Turn struct {
	At     time.Time
	Height float64
	High   bool
}

// step is how finely the curve is searched before a turn is refined.
const step = 10 * time.Minute

// Turns lists the high and low waters from one time to another, each to the minute.
func (s Site) Turns(from, to time.Time) []Turn {
	var out []Turn
	prev, cur := s.Height(from.Add(-step)), s.Height(from)
	for t := from; t.Before(to); t = t.Add(step) {
		next := s.Height(t.Add(step))
		if (cur >= prev && cur > next) || (cur <= prev && cur < next) {
			at := s.refine(t.Add(-step), t.Add(step), cur > next)
			if !at.Before(from) && at.Before(to) {
				out = append(out, Turn{At: at, Height: s.Height(at), High: cur > next})
			}
		}
		prev, cur = cur, next
	}
	return out
}

// refine narrows a turn between two times by golden section to the minute.
func (s Site) refine(a, b time.Time, high bool) time.Time {
	sign := 1.0
	if !high {
		sign = -1
	}
	f := func(t time.Time) float64 { return sign * s.Height(t) }
	const g = 0.6180339887498949
	for b.Sub(a) > 30*time.Second {
		span := b.Sub(a)
		c := b.Add(-time.Duration(float64(span) * g))
		d := a.Add(time.Duration(float64(span) * g))
		if f(c) > f(d) {
			b = d
		} else {
			a = c
		}
	}
	return a.Add(b.Sub(a) / 2).Round(time.Minute)
}

// Window is a stretch with the water below a level.
type Window struct {
	From, To time.Time
	Lowest   float64
}

// Hours is the window's length.
func (w Window) Hours() float64 { return w.To.Sub(w.From).Hours() }

// Below lists the stretches from one time to another with the water below a level, each
// end found to the minute. A stretch running past either end is cut at it.
func (s Site) Below(from, to time.Time, level float64) []Window {
	var out []Window
	in := s.Height(from) < level
	var cur Window
	if in {
		cur = Window{From: from, Lowest: s.Height(from)}
	}
	for t := from; t.Before(to); t = t.Add(step) {
		next := t.Add(step)
		if next.After(to) {
			next = to
		}
		h := s.Height(next)
		if in {
			cur.Lowest = math.Min(cur.Lowest, h)
		}
		if (h < level) != in {
			cross := s.crossing(t, next, level)
			if in {
				cur.To = cross
				out = append(out, cur)
			} else {
				cur = Window{From: cross, Lowest: math.Min(level, h)}
			}
			in = !in
		}
	}
	if in {
		cur.To = to
		out = append(out, cur)
	}
	for i := range out {
		for _, x := range s.Turns(out[i].From, out[i].To) {
			if !x.High {
				out[i].Lowest = math.Min(out[i].Lowest, x.Height)
			}
		}
	}
	return out
}

// crossing finds by bisection the minute the water crosses a level between two times.
func (s Site) crossing(a, b time.Time, level float64) time.Time {
	below := s.Height(a) < level
	for b.Sub(a) > 30*time.Second {
		mid := a.Add(b.Sub(a) / 2)
		if (s.Height(mid) < level) == below {
			a = mid
		} else {
			b = mid
		}
	}
	return a.Add(b.Sub(a) / 2).Round(time.Minute)
}
