package closure_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/closure"
)

var start = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

// hours builds a log of one reading an hour from the start.
func hours(mm ...float64) []closure.Rain {
	out := make([]closure.Rain, len(mm))
	for i, m := range mm {
		out[i] = closure.Rain{At: start.Add(time.Duration(i) * time.Hour), Mm: m}
	}
	return out
}

func at(h int) time.Time { return start.Add(time.Duration(h) * time.Hour) }

func TestRead(t *testing.T) {
	log, err := closure.Read(strings.NewReader("time,mm\n2025-01-01 00:00,0\n\n2025-01-01 01:00,2.5\n"))
	if err != nil || len(log) != 2 || log[1].Mm != 2.5 || !log[1].At.Equal(at(1)) {
		t.Fatalf("%v %+v", err, log)
	}
	// The other heading a gauge writes, in either order.
	log, err = closure.Read(strings.NewReader("rain_mm,time\n1,2025-01-01 00:00\n"))
	if err != nil || len(log) != 1 || log[0].Mm != 1 {
		t.Fatalf("%v %+v", err, log)
	}
}

func TestReadRefuses(t *testing.T) {
	for text, why := range map[string]string{
		"":                                "empty",
		"time,mm\n":                       "no hours",
		"when,mm\n2025-01-01 00:00,1\n":   "a time column",
		"time,mm\nsoon,1\n":               "line 2",
		"time,mm\n2025-01-01 00:00,-1\n":  "an hour's rain",
		"time,mm\n2025-01-01 00:00,NaN\n": "an hour's rain",
		"time,mm\n2025-01-01 00:00,400\n": "an hour's rain",
		"time,mm\n2025-01-01 00:00\n":     "short",
		"time,mm\n\n\n2025-01-01 01:00,1\n2025-01-01 00:00,1\n": "line 5: 2025-01-01 00:00 does not come after",
		"time,mm\n2025-01-01 00:00,1\n2025-01-01 00:00,1\n":     "does not come after",
	} {
		_, err := closure.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v, want %q", text, err, why)
		}
	}
}

var rule = closure.Rule{Trigger: 10, Within: 3 * time.Hour, Close: 12 * time.Hour}

func TestClosures(t *testing.T) {
	// 4 + 4 + 4 reaches 10 in the third hour; nothing else comes near.
	cs := closure.Closures(hours(0, 4, 4, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0), rule)
	if len(cs) != 1 || !cs[0].From.Equal(at(3)) || !cs[0].To.Equal(at(15)) || cs[0].Hours() != 12 || cs[0].Peak != 12 {
		t.Fatalf("%+v", cs)
	}
	// The window holds three hours: rain four hours apart never adds up.
	if cs := closure.Closures(hours(6, 0, 0, 6, 0, 0, 6), rule); len(cs) != 0 {
		t.Errorf("%+v", cs)
	}
	// Exactly the trigger closes.
	if cs := closure.Closures(hours(5, 5), rule); len(cs) != 1 || !cs[0].From.Equal(at(1)) {
		t.Errorf("%+v", cs)
	}
}

func TestClosuresRunTogether(t *testing.T) {
	// A second storm inside the first closure stretches it to 12 hours after the last hour
	// still over the trigger, and keeps the wetter peak.
	mm := make([]float64, 40)
	mm[2], mm[10], mm[11] = 11, 7, 8
	cs := closure.Closures(hours(mm...), rule)
	if len(cs) != 1 || !cs[0].From.Equal(at(2)) || !cs[0].To.Equal(at(24)) || cs[0].Peak != 15 ||
		!cs[0].PeakAt.Equal(at(11)) {
		t.Fatalf("%+v", cs)
	}
	// Rain stays in the window three hours, so the first closure opens at hour 16, and
	// one that comes after that is a closure of its own.
	mm[10], mm[11], mm[30] = 0, 0, 12
	cs = closure.Closures(hours(mm...), rule)
	if len(cs) != 2 || !cs[0].To.Equal(at(16)) || !cs[1].From.Equal(at(30)) {
		t.Fatalf("%+v", cs)
	}
}

func TestClosuresGapIsDry(t *testing.T) {
	// A day missing from the log: rain either side of it is never summed together.
	log := []closure.Rain{{At: at(0), Mm: 6}, {At: at(24), Mm: 6}, {At: at(25), Mm: 6}}
	cs := closure.Closures(log, rule)
	if len(cs) != 1 || !cs[0].From.Equal(at(25)) || cs[0].Peak != 12 {
		t.Fatalf("%+v", cs)
	}
}

func TestWithin(t *testing.T) {
	cs := []closure.Closure{{From: at(3), To: at(15)}, {From: at(30), To: at(40)}}
	for _, c := range []struct {
		from, to int
		want     float64
	}{{0, 50, 22}, {0, 10, 7}, {10, 35, 10}, {16, 29, 0}, {32, 32, 0}} {
		if got := closure.Within(cs, at(c.from), at(c.to)); got != c.want {
			t.Errorf("%d to %d: %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestClosed(t *testing.T) {
	cs := []closure.Closure{{From: at(3), To: at(15)}, {From: at(30), To: at(40)}}
	for h, want := range map[int]bool{2: false, 3: true, 14: true, 15: false, 29: false, 35: true, 40: false} {
		if _, got := closure.Closed(cs, at(h)); got != want {
			t.Errorf("hour %d closed %v", h, got)
		}
	}
	if c, _ := closure.Closed(cs, at(31)); !c.From.Equal(at(30)) {
		t.Errorf("%+v", c)
	}
}

// The sliding sum must match summing each window afresh.
func TestClosuresMatchesSums(t *testing.T) {
	mm := make([]float64, 500)
	seed := uint32(7)
	for i := range mm {
		seed = seed*1664525 + 1013904223
		if seed%9 == 0 {
			mm[i] = float64(seed%70) / 10
		}
	}
	log := hours(mm...)
	cs := closure.Closures(log, rule)
	for i := range log {
		sum := 0.0
		for j := i; j >= 0 && j > i-3; j-- {
			sum += mm[j]
		}
		if sum >= rule.Trigger {
			if _, ok := closure.Closed(cs, at(i)); !ok {
				t.Fatalf("hour %d sums %.1f and is open", i, sum)
			}
			if _, ok := closure.Closed(cs, at(i+11)); !ok {
				t.Fatalf("hour %d sums %.1f and opens early", i, sum)
			}
		}
	}
	for k, c := range cs {
		if k > 0 && !c.From.After(cs[k-1].To) {
			t.Errorf("closures %d and %d overlap", k-1, k)
		}
		if _, ok := closure.Closed(cs, c.To); ok {
			t.Errorf("closure %d is still closed when it opens", k)
		}
	}
	if len(cs) == 0 {
		t.Fatal(fmt.Sprint("the log never closed: ", mm[:40]))
	}
}
