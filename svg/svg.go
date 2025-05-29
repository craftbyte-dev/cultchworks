// Package svg draws the charts the commands write: lines over time on a plain grid, with
// levels across them and marked points, as a standalone SVG file a browser opens.
package svg

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

// Point is one value at one time.
type Point struct {
	At time.Time
	V  float64
}

// Series is a line.
type Series struct {
	Name   string
	Points []Point
}

// Level is a line across the chart at one value, such as a working level.
type Level struct {
	Name string
	V    float64
}

// Mark is a labelled point, such as a high water.
type Mark struct {
	Point
	Label string
}

// Chart is a chart of values over time.
type Chart struct {
	Title, Unit   string
	Width, Height int // in pixels; 0 gives 900 by 360
	Series        []Series
	Levels        []Level
	Marks         []Mark
}

// The margins around the plot, pixels.
const (
	left, right, top, bottom = 64, 20, 36, 40
)

// colours are the series' strokes, in turn.
var colours = []string{"#1f5f8b", "#b5651d", "#3c7a3c", "#7a3c7a"}

// MaxPoints is the most points a chart draws in all.
const MaxPoints = 100000

// Write draws the chart.
func (c Chart) Write(w io.Writer) error {
	width, height := c.Width, c.Height
	if width == 0 && height == 0 {
		width, height = 900, 360
	}
	if width < 200 || height < 120 || width > 10000 || height > 10000 {
		return fmt.Errorf("a chart of %d by %d pixels", width, height)
	}
	var from, to time.Time
	lo, hi := math.Inf(1), math.Inf(-1)
	n := 0
	see := func(p Point) error {
		if math.IsNaN(p.V) || math.IsInf(p.V, 0) {
			return fmt.Errorf("a value of %v at %s", p.V, p.At.Format(time.DateTime))
		}
		if from.IsZero() || p.At.Before(from) {
			from = p.At
		}
		if p.At.After(to) {
			to = p.At
		}
		lo, hi = math.Min(lo, p.V), math.Max(hi, p.V)
		return nil
	}
	for _, s := range c.Series {
		for _, p := range s.Points {
			if err := see(p); err != nil {
				return fmt.Errorf("%s: %w", s.Name, err)
			}
		}
		n += len(s.Points)
	}
	if n == 0 {
		return errors.New("the chart has nothing to draw")
	}
	if n > MaxPoints {
		return fmt.Errorf("the chart has %d points; it draws at most %d", n, MaxPoints)
	}
	for _, m := range c.Marks {
		if err := see(m.Point); err != nil {
			return err
		}
	}
	for _, l := range c.Levels {
		if err := see(Point{At: from, V: l.V}); err != nil {
			return fmt.Errorf("%s: %w", l.Name, err)
		}
	}
	if !to.After(from) {
		to = from.Add(time.Hour)
	}
	ticks := Ticks(lo, hi, 6)
	lo, hi = math.Min(lo, ticks[0]), math.Max(hi, ticks[len(ticks)-1])
	if hi == lo {
		lo, hi = lo-1, hi+1
	}
	pw, ph := float64(width-left-right), float64(height-top-bottom)
	x := func(t time.Time) float64 { return left + pw*float64(t.Sub(from))/float64(to.Sub(from)) }
	y := func(v float64) float64 { return top + ph*(hi-v)/(hi-lo) }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="sans-serif" font-size="12">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#ffffff"/>`+"\n", width, height)
	fmt.Fprintf(&b, `<text x="%d" y="22" font-size="15">%s</text>`+"\n", left, esc(c.Title))
	for _, v := range ticks {
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#dddddd"/>`+"\n", left, y(v), width-right, y(v))
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" text-anchor="end">%s</text>`+"\n", left-6, y(v)+4, esc(label(v, ticks)))
	}
	if c.Unit != "" {
		fmt.Fprintf(&b, `<text x="14" y="%.1f" transform="rotate(-90 14 %.1f)" text-anchor="middle">%s</text>`+"\n",
			top+ph/2, top+ph/2, esc(c.Unit))
	}
	for _, t := range timeTicks(from, to) {
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#eeeeee"/>`+"\n", x(t.at), top, x(t.at), height-bottom)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle">%s</text>`+"\n", x(t.at), height-bottom+16, esc(t.text))
	}
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.0f" height="%.0f" fill="none" stroke="#888888"/>`+"\n", left, top, pw, ph)
	for _, l := range c.Levels {
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#c0392b" stroke-dasharray="6 4"/>`+"\n",
			left, y(l.V), width-right, y(l.V))
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" text-anchor="end" fill="#c0392b">%s</text>`+"\n", width-right-4, y(l.V)-4, esc(l.Name))
	}
	for i, s := range c.Series {
		pts := make([]string, len(s.Points))
		for j, p := range s.Points {
			pts[j] = fmt.Sprintf("%.1f,%.1f", x(p.At), y(p.V))
		}
		fmt.Fprintf(&b, `<polyline fill="none" stroke="%s" stroke-width="1.6" points="%s"><title>%s</title></polyline>`+"\n",
			colours[i%len(colours)], strings.Join(pts, " "), esc(s.Name))
	}
	for _, m := range c.Marks {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3" fill="#333333"/>`+"\n", x(m.At), y(m.V))
		if m.Label != "" {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-size="10">%s</text>`+"\n", x(m.At), y(m.V)-7, esc(m.Label))
		}
	}
	b.WriteString("</svg>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// Ticks gives round values from at or under lo to at or over hi: steps of 1, 2 or 5 times
// a power of ten, the one whose count of ticks comes nearest n, the narrower on a tie.
func Ticks(lo, hi float64, n int) []float64 {
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi == lo {
		return []float64{lo}
	}
	exp := int(math.Floor(math.Log10((hi - lo) / float64(max(n-1, 1)))))
	var best struct{ m, exp, a, b int }
	bestOff := math.MaxInt
	for _, c := range []struct{ m, exp int }{{1, exp}, {2, exp}, {5, exp}, {1, exp + 1}} {
		step := float64(c.m) * math.Pow(10, float64(c.exp))
		a, b := int(math.Floor(lo/step)), int(math.Ceil(hi/step))
		if off := abs(b - a + 1 - n); off < bestOff {
			best, bestOff = struct{ m, exp, a, b int }{c.m, c.exp, a, b}, off
		}
	}
	// A range too narrow for its size to count in steps has only its ends.
	if count := best.b - best.a + 1; count < 1 || count > 1000 {
		return []float64{lo, hi}
	}
	// Each tick is a whole number of steps, made from whole numbers so 3.3 is not
	// 3.3000000000000003.
	out := make([]float64, 0, best.b-best.a+1)
	for i := best.a; i <= best.b; i++ {
		if best.exp < 0 {
			out = append(out, float64(i*best.m)/math.Pow(10, float64(-best.exp)))
		} else {
			out = append(out, float64(i*best.m)*math.Pow(10, float64(best.exp)))
		}
	}
	if math.IsInf(out[0], 0) || math.IsInf(out[len(out)-1], 0) {
		return []float64{lo, hi}
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// label writes a tick with as many decimals as the step between ticks needs.
func label(v float64, ticks []float64) string {
	d := 0
	if len(ticks) > 1 {
		step := ticks[1] - ticks[0]
		for d < 6 && math.Abs(step*math.Pow(10, float64(d))-math.Round(step*math.Pow(10, float64(d)))) > 1e-9 {
			d++
		}
	}
	s := fmt.Sprintf("%.*f", d, v)
	if s == "-0" || strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}

type timeTick struct {
	at   time.Time
	text string
}

// timeTicks marks every day over a short span, every week over a longer one and every
// month over a season or more.
func timeTicks(from, to time.Time) []timeTick {
	span := to.Sub(from)
	var out []timeTick
	switch {
	case span <= 2*24*time.Hour:
		start := from.Truncate(6 * time.Hour)
		for t := start; !t.After(to); t = t.Add(6 * time.Hour) {
			if !t.Before(from) {
				out = append(out, timeTick{t, t.Format("Jan 2 15:04")})
			}
		}
	case span <= 21*24*time.Hour:
		day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, from.Location())
		for t := day; !t.After(to); t = t.AddDate(0, 0, 1) {
			if !t.Before(from) {
				out = append(out, timeTick{t, t.Format("Jan 2")})
			}
		}
	case span <= 120*24*time.Hour:
		day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, from.Location())
		for t := day; !t.After(to); t = t.AddDate(0, 0, 7) {
			if !t.Before(from) {
				out = append(out, timeTick{t, t.Format("Jan 2")})
			}
		}
	default:
		month := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, from.Location())
		step := 1
		if span > 3*366*24*time.Hour {
			step = 6
		} else if span > 400*24*time.Hour {
			step = 3
		}
		for t := month; !t.After(to); t = t.AddDate(0, step, 0) {
			if !t.Before(from) {
				out = append(out, timeTick{t, t.Format("Jan 2006")})
			}
		}
	}
	return out
}
