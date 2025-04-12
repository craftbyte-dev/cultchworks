package depuration_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/depuration"
)

var t0 = time.Date(2025, 4, 7, 8, 0, 0, 0, time.UTC)

// steady builds a log of one reading every 15 minutes for n hours of good water, then
// lets spoil change any reading.
func steady(n float64, spoil func(h float64, r *depuration.Reading)) []depuration.Reading {
	var out []depuration.Reading
	for i := 0; float64(i) <= n*4; i++ {
		h := float64(i) / 4
		r := depuration.Reading{At: t0.Add(time.Duration(i) * 15 * time.Minute), Temp: 11, Salinity: 31}
		if spoil != nil {
			spoil(h, &r)
		}
		if r.At.IsZero() {
			continue
		}
		out = append(out, r)
	}
	return out
}

func TestReadLog(t *testing.T) {
	log, err := depuration.ReadLog(strings.NewReader("time,salinity,temp\n2025-04-07 08:00,31,10.5\n\n2025-04-07 08:15,30.9,10.4\n"))
	if err != nil || len(log) != 2 || log[0].Temp != 10.5 || log[1].Salinity != 30.9 || !log[0].At.Equal(t0) {
		t.Fatalf("%v %+v", err, log)
	}
}

func TestReadLogRefuses(t *testing.T) {
	h := "time,temp,salinity\n"
	for text, why := range map[string]string{
		"":                              "empty",
		h:                               "no readings",
		"time,temp\n":                   "no salinity column",
		h + "08:00,10,31\n":             "line 2",
		h + "2025-04-07 08:00,hot,31\n": "not a water temperature",
		h + "2025-04-07 08:00,45,31\n":  "not a water temperature",
		h + "2025-04-07 08:00,10,50\n":  "not a practical salinity",
		h + "2025-04-07 08:00,10\n":     "not a practical salinity",
		h + "2025-04-07 08:00,10,31\n\n2025-04-07 08:00,10,31\n": "line 4: 2025-04-07 08:00 does not come after",
	} {
		_, err := depuration.ReadLog(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v, want %q", text, err, why)
		}
	}
}

func TestFollowAClean(t *testing.T) {
	run := depuration.Follow(steady(50, nil), find(t, "pacific"), 42, time.Hour)
	if !run.Start.Equal(t0) || !run.Ready.Equal(t0.Add(42*time.Hour)) || run.Counted != 42 || len(run.Breaches) != 0 {
		t.Fatalf("%+v", run)
	}
	// A log that ends first is not done, and says how far it got.
	run = depuration.Follow(steady(30, nil), find(t, "pacific"), 42, time.Hour)
	if !run.Ready.IsZero() || run.Counted != 30 {
		t.Fatalf("%+v", run)
	}
}

func TestFollowRestartsOnABreach(t *testing.T) {
	log := steady(70, func(h float64, r *depuration.Reading) {
		if h >= 10 && h < 12 {
			r.Temp = 7.5 - h/10
		}
		if h == 11 {
			r.Salinity = 19
		}
	})
	run := depuration.Follow(log, find(t, "pacific"), 42, time.Hour)
	if len(run.Breaches) != 1 {
		t.Fatalf("%+v", run)
	}
	b := run.Breaches[0]
	if !b.From.Equal(t0.Add(10*time.Hour)) || !b.To.Equal(t0.Add(12*time.Hour)) || b.Freshest != 19 ||
		fmt.Sprintf("%.3f", b.Coldest) != "6.325" || b.Warmest != 6.5 {
		t.Errorf("%+v", b)
	}
	if !run.Start.Equal(t0.Add(12*time.Hour)) || !run.Ready.Equal(t0.Add(54*time.Hour)) {
		t.Errorf("%+v", run)
	}
	// Mussels purify down to 5 C, so the same water never stopped them; only the salt did.
	run = depuration.Follow(log, find(t, "mussel"), 42, time.Hour)
	if len(run.Breaches) != 0 || !run.Ready.Equal(t0.Add(42*time.Hour)) {
		t.Errorf("%+v", run)
	}
}

func TestFollowWarmAndStartingOut(t *testing.T) {
	// A log that opens out of bounds starts its clock only when the water comes right.
	log := steady(50, func(h float64, r *depuration.Reading) {
		if h < 1 {
			r.Temp = 21
		}
	})
	run := depuration.Follow(log, find(t, "pacific"), 42, time.Hour)
	if len(run.Breaches) != 1 || run.Breaches[0].Warmest != 21 || !run.Start.Equal(t0.Add(time.Hour)) ||
		!run.Ready.Equal(t0.Add(43*time.Hour)) {
		t.Fatalf("%+v", run)
	}
	// Water that never comes right never starts the clock.
	run = depuration.Follow(steady(5, func(_ float64, r *depuration.Reading) { r.Temp = 4 }), find(t, "pacific"), 42,
		time.Hour)
	if !run.Start.IsZero() || len(run.Breaches) != 1 || !run.Breaches[0].To.IsZero() {
		t.Fatalf("%+v", run)
	}
}

func TestFollowSkipsGaps(t *testing.T) {
	// The probe is out from hour 20 to hour 22: two hours that do not count.
	log := steady(50, func(h float64, r *depuration.Reading) {
		if h > 20 && h < 22 {
			r.At = time.Time{}
		}
	})
	run := depuration.Follow(log, find(t, "pacific"), 42, time.Hour)
	if len(run.Gaps) != 1 || !run.Gaps[0].From.Equal(t0.Add(20*time.Hour)) || !run.Ready.Equal(t0.Add(44*time.Hour)) {
		t.Fatalf("%+v", run)
	}
	// Allowing a longer gap counts it.
	run = depuration.Follow(log, find(t, "pacific"), 42, 2*time.Hour)
	if len(run.Gaps) != 0 || !run.Ready.Equal(t0.Add(42*time.Hour)) {
		t.Fatalf("%+v", run)
	}
}

func TestFollowReadyBetweenReadings(t *testing.T) {
	// Readings an hour apart: a 41.5 hour cycle ends half way between two of them.
	var log []depuration.Reading
	for h := 0; h <= 45; h++ {
		log = append(log, depuration.Reading{At: t0.Add(time.Duration(h) * time.Hour), Temp: 11, Salinity: 31})
	}
	run := depuration.Follow(log, find(t, "pacific"), 41.5, time.Hour)
	if !run.Ready.Equal(t0.Add(41*time.Hour + 30*time.Minute)) {
		t.Fatalf("%+v", run)
	}
}
