package shelf_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/shelf"
)

func TestReadLog(t *testing.T) {
	rs, err := shelf.ReadLog(strings.NewReader("temp,time\n13.9,2025-03-10 06:00\n\n12.1,2025-03-10 06:30\n"))
	if err != nil || len(rs) != 2 || rs[1].Temp != 12.1 || !rs[0].At.Equal(t0) {
		t.Fatalf("%v %+v", err, rs)
	}
}

func TestReadLogRefuses(t *testing.T) {
	h := "time,temp\n"
	for text, why := range map[string]string{
		"":                            "empty",
		h:                             "no readings",
		"time,celsius\n":              "a temp column",
		h + "06:00,4\n":               "line 2",
		h + "2025-03-10 06:00,warm\n": "not a temperature",
		h + "2025-03-10 06:00,90\n":   "not a temperature",
		h + "2025-03-10 06:00\n":      "short",
		h + "2025-03-10 06:00,4\n\n2025-03-10 05:00,4\n":                   "line 4: 2025-03-10 05:00 does not come after",
		h + "2024-01-01 00:00,4\n2025-01-01 00:00,4\n2025-01-01 00:01,4\n": "line 4: 2025-01-01 00:01 is more than a year after the first reading, 2024-01-01 00:00",
		h + "0000-01-10 00:00,4\n1000-01-10 00:00,4\n":                     "line 3",
	} {
		_, err := shelf.ReadLog(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v, want %q", text, err, why)
		}
	}
}

func TestOutsideAndChilled(t *testing.T) {
	rs := []shelf.Reading{{At: t0, Temp: 14}, {At: t0.Add(2 * time.Hour), Temp: 6}, {At: t0.Add(5 * time.Hour), Temp: 1},
		{At: t0.Add(6 * time.Hour), Temp: 11}}
	under, over := shelf.Outside(rs, t0.Add(9*time.Hour), shelf.Coldest, shelf.Warmest)
	if under != 1 || over != 5 {
		t.Errorf("under %v over %v", under, over)
	}
	// The edges are in.
	under, over = shelf.Outside([]shelf.Reading{{At: t0, Temp: 2}, {At: t0.Add(time.Hour), Temp: 10}}, t0.Add(2*time.Hour),
		shelf.Coldest, shelf.Warmest)
	if under != 0 || over != 0 {
		t.Errorf("under %v over %v", under, over)
	}
	if r, ok := shelf.Chilled(rs, 10); !ok || r.Temp != 6 {
		t.Errorf("%+v %v", r, ok)
	}
	if _, ok := shelf.Chilled(rs[:1], 10); ok {
		t.Error("chilled at 14 C")
	}
}

// A log may run a whole year, a leap year included, and no further.
func TestReadLogTakesAYear(t *testing.T) {
	rs, err := shelf.ReadLog(strings.NewReader("time,temp\n2024-01-01 00:00,4\n2024-07-01 00:00,5\n2025-01-01 00:00,4\n"))
	if err != nil || len(rs) != 3 || rs[2].At.Sub(rs[0].At) != shelf.MaxSpan {
		t.Fatalf("%v %v", rs, err)
	}
	under, over := shelf.Outside(rs, rs[2].At.Add(time.Hour), 4.5, 4.8)
	if under != 366*24+1-184*24 || over != 184*24 {
		t.Errorf("%v under, %v over", under, over)
	}
}
