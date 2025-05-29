package svg_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/svg"
)

func TestTicksAreRound(t *testing.T) {
	for _, c := range []struct {
		lo, hi float64
		n      int
		want   string
	}{
		{0.58, 5.54, 6, "0 1 2 3 4 5 6"},
		{0.12, 0.93, 5, "0 0.2 0.4 0.6 0.8 1"},
		{-3, 7, 6, "-4 -2 0 2 4 6 8"},
		{1012, 1013.4, 4, "1012 1012.5 1013 1013.5"},
		{40, 40, 6, "40"},
		{9, 1, 5, "0 2 4 6 8 10"},
		{0, 8, 4, "0 2 4 6 8"},
	} {
		var got []string
		for _, v := range svg.Ticks(c.lo, c.hi, c.n) {
			got = append(got, strconv.FormatFloat(v, 'f', -1, 64))
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%v to %v: %v, not %s", c.lo, c.hi, got, c.want)
		}
	}
}

// Whatever the range, the ticks run evenly from at or under it to at or over it, in steps
// of 1, 2 or 5 times a power of ten.
func TestTicksCoverTheRange(t *testing.T) {
	for _, r := range [][2]float64{{0, 1e-3}, {-0.7, 0.2}, {3.3, 3.31}, {0, 47000}, {-1e6, 1e6}, {17.2, 19.9}} {
		ts := svg.Ticks(r[0], r[1], 6)
		if ts[0] > r[0] || ts[len(ts)-1] < r[1] || len(ts) < 3 || len(ts) > 12 {
			t.Errorf("%v: %v", r, ts)
			continue
		}
		step := ts[1] - ts[0]
		m := step / math.Pow(10, math.Floor(math.Log10(step)))
		if math.Abs(m-1) > 1e-9 && math.Abs(m-2) > 1e-9 && math.Abs(m-5) > 1e-9 {
			t.Errorf("%v: a step of %v", r, step)
		}
		for i := 2; i < len(ts); i++ {
			if math.Abs(ts[i]-ts[i-1]-step) > step*1e-9 {
				t.Errorf("%v: uneven at %d: %v", r, i, ts)
			}
		}
	}
}

var start = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

func wave(hours int, every time.Duration) []svg.Point {
	var out []svg.Point
	for at := start; !at.After(start.Add(time.Duration(hours) * time.Hour)); at = at.Add(every) {
		h := at.Sub(start).Hours()
		out = append(out, svg.Point{At: at, V: 3 + 2.4*math.Cos(2*math.Pi*h/12.42)})
	}
	return out
}

// drawn is what a test reads back from a chart: its texts, and the points of its lines and
// marks.
type drawn struct {
	texts   []string
	lines   [][][2]float64
	circles [][2]float64
}

func draw(t *testing.T, c svg.Chart) (string, drawn) {
	t.Helper()
	var b bytes.Buffer
	if err := c.Write(&b); err != nil {
		t.Fatal(err)
	}
	var d drawn
	dec := xml.NewDecoder(bytes.NewReader(b.Bytes()))
	inText := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not XML: %v", err)
		}
		switch x := tok.(type) {
		case xml.StartElement:
			attr := map[string]string{}
			for _, a := range x.Attr {
				attr[a.Name.Local] = a.Value
			}
			switch x.Name.Local {
			case "text":
				inText = true
			case "polyline":
				var pts [][2]float64
				for _, p := range strings.Fields(attr["points"]) {
					xs, ys, _ := strings.Cut(p, ",")
					px, _ := strconv.ParseFloat(xs, 64)
					py, _ := strconv.ParseFloat(ys, 64)
					pts = append(pts, [2]float64{px, py})
				}
				d.lines = append(d.lines, pts)
			case "circle":
				px, _ := strconv.ParseFloat(attr["cx"], 64)
				py, _ := strconv.ParseFloat(attr["cy"], 64)
				d.circles = append(d.circles, [2]float64{px, py})
			}
		case xml.CharData:
			if inText {
				d.texts = append(d.texts, string(x))
			}
		case xml.EndElement:
			inText = false
		}
	}
	return b.String(), d
}

func TestAChartDrawsInsideItsFrame(t *testing.T) {
	pts := wave(48, 10*time.Minute)
	_, d := draw(t, svg.Chart{Title: "Bay <3> & Creek", Unit: "m", Series: []svg.Series{{Name: "height", Points: pts}},
		Levels: []svg.Level{{Name: "work under", V: 1.4}},
		Marks:  []svg.Mark{{Point: pts[0], Label: "high"}, {Point: svg.Point{At: start.Add(6*time.Hour + 13*time.Minute), V: 0.6}, Label: "low"}}})
	if len(d.lines) != 1 || len(d.lines[0]) != len(pts) {
		t.Fatalf("%d lines", len(d.lines))
	}
	for _, p := range d.lines[0] {
		if p[0] < 64 || p[0] > 880 || p[1] < 36 || p[1] > 320 {
			t.Fatalf("a point at %v is outside the frame", p)
		}
	}
	// Time runs left to right and a higher value is drawn higher up.
	if first, last := d.lines[0][0], d.lines[0][len(pts)-1]; first[0] != 64 || last[0] != 880 {
		t.Errorf("from %v to %v", first, last)
	}
	if len(d.circles) != 2 || d.circles[0][1] >= d.circles[1][1] {
		t.Errorf("marks %v", d.circles)
	}
	joined := strings.Join(d.texts, "|")
	for _, want := range []string{"Bay <3> & Creek", "|m|", "work under", "high", "low", "Mar 1 00:00", "Mar 2 18:00", "|0|", "|6|"} {
		if !strings.Contains("|"+joined+"|", want) {
			t.Errorf("the chart lacks %q: %s", want, joined)
		}
	}
}

func TestTheTimeAxisFitsTheSpan(t *testing.T) {
	for _, c := range []struct {
		hours int
		want  string
		not   string
	}{
		{48, "Mar 1 06:00", "Mar 2|"},
		{24 * 7, "|Mar 5|", "06:00"},
		{24 * 60, "|Mar 15|", "|Mar 16|"},
		{24 * 365, "|Jun 2025|", "|Mar 2|"},
		{24 * 365 * 2, "|Jun 2026|", "|May 2026|"},
	} {
		_, d := draw(t, svg.Chart{Series: []svg.Series{{Points: wave(c.hours, time.Duration(c.hours)*time.Minute)}}})
		joined := "|" + strings.Join(d.texts, "|") + "|"
		if !strings.Contains(joined, c.want) || strings.Contains(joined, c.not) {
			t.Errorf("%d h: %s", c.hours, joined)
		}
	}
}

// Every label on an axis takes the decimals its step needs, the same for all.
func TestTickLabelsTakeTheDecimalsTheStepNeeds(t *testing.T) {
	_, d := draw(t, svg.Chart{Series: []svg.Series{{Points: []svg.Point{{At: start, V: 0.12}, {At: start.Add(time.Hour), V: 0.93}}}}})
	joined := "|" + strings.Join(d.texts, "|") + "|"
	if !strings.Contains(joined, "|0.0|0.2|0.4|0.6|0.8|1.0|") {
		t.Errorf("%s", joined)
	}
}

func TestAChartRefuses(t *testing.T) {
	var b bytes.Buffer
	for _, c := range []struct {
		chart svg.Chart
		why   string
	}{
		{svg.Chart{}, "nothing to draw"},
		{svg.Chart{Series: []svg.Series{{Name: "s", Points: []svg.Point{{At: start, V: math.NaN()}}}}}, "s: a value of NaN"},
		{svg.Chart{Series: []svg.Series{{Points: wave(1, time.Minute)}}, Levels: []svg.Level{{Name: "l", V: math.Inf(1)}}}, "l: a value of +Inf"},
		{svg.Chart{Width: 100, Height: 50, Series: []svg.Series{{Points: wave(1, time.Minute)}}}, "100 by 50 pixels"},
		{svg.Chart{Series: []svg.Series{{Points: make([]svg.Point, svg.MaxPoints+1)}}}, "at most 100000"},
	} {
		err := c.chart.Write(&b)
		if err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%v, wanted %q", err, c.why)
		}
	}
}

// One point, or a flat line, still has a range to draw in.
func TestAFlatChartDraws(t *testing.T) {
	_, d := draw(t, svg.Chart{Series: []svg.Series{{Points: []svg.Point{{At: start, V: 4}}}}})
	if len(d.lines) != 1 || math.IsNaN(d.lines[0][0][1]) {
		t.Errorf("%v", d.lines)
	}
	out, _ := draw(t, svg.Chart{Series: []svg.Series{{Points: []svg.Point{{At: start, V: 0}, {At: start.Add(time.Hour), V: 0}}}}})
	if strings.Contains(out, "NaN") || strings.Contains(out, "Inf") {
		t.Errorf("%s", out)
	}
}

// A range too narrow for the size of its values is drawn between its ends.
func TestTicksOfANarrowRangeFarOut(t *testing.T) {
	for _, r := range [][2]float64{{1e300, 1e300 * (1 + 1e-15)}, {-1e300, 1e300}, {math.MaxFloat64 / 2, math.MaxFloat64}} {
		ts := svg.Ticks(r[0], r[1], 6)
		if len(ts) < 2 || len(ts) > 1000 || ts[0] > r[0] || ts[len(ts)-1] < r[1] || math.IsInf(ts[len(ts)-1], 0) {
			t.Errorf("%v: %d ticks, %v to %v", r, len(ts), ts[0], ts[len(ts)-1])
		}
	}
}
