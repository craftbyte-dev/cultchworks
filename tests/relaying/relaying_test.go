package relaying_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/relaying"
)

func TestWhereALotMayGo(t *testing.T) {
	for _, c := range []struct {
		from, to string
		why      string
	}{
		{"B", "A", ""},
		{"C", "A", ""},
		{"C", "B", ""},
		{"A", "A", "needs no relaying"},
		{"B", "B", "class B lot is relaid in class A water, not class B"},
		{"B", "C", "not class C"},
		{"C", "C", "class A or B water, not class C"},
		{"C", "prohibited", "not class prohibited"},
		{"prohibited", "A", "from a prohibited area may not be relaid"},
	} {
		err := relaying.Allowed(c.from, c.to)
		if (c.why == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s to %s: %v", c.from, c.to, err)
		}
	}
}

var day = func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }

func TestTwoMonthsOfFeeding(t *testing.T) {
	p, err := relaying.For(day("2025-02-03"), func(time.Time) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	// Two calendar months from 3 February are 59 days; out on the 3 April.
	if p.Days != 59 || p.Cold != 0 || !p.Out.Equal(day("2025-04-03")) || !p.In.Equal(day("2025-02-03")) {
		t.Errorf("%+v", p)
	}
	// In a leap year February has a day more.
	if p, _ := relaying.For(day("2024-02-03"), func(time.Time) bool { return true }); p.Days != 60 {
		t.Errorf("%+v", p)
	}
	// The time of day it went in does not matter.
	if p, _ := relaying.For(day("2025-02-03").Add(15*time.Hour), func(time.Time) bool { return true }); !p.Out.Equal(day("2025-04-03")) {
		t.Errorf("%+v", p)
	}
}

func TestColdDaysPutTheEndBack(t *testing.T) {
	// Too cold every Sunday.
	p, err := relaying.For(day("2025-06-02"), func(d time.Time) bool { return d.Weekday() != time.Sunday })
	if err != nil {
		t.Fatal(err)
	}
	// 2 June to 2 August is 61 days to feed; 61 days of six a week take ten Sundays.
	if p.Days != 61 || p.Cold != 10 || !p.Out.Equal(day("2025-08-12")) {
		t.Errorf("%+v", p)
	}
	if _, err := relaying.For(day("2025-06-02"), func(time.Time) bool { return false }); !errors.Is(err, relaying.ErrTooCold) {
		t.Error(err)
	}
}
