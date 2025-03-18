package growth_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/growth"
	"github.com/craftbyte-dev/cultchworks/species"
)

var uk = growth.Year{8, 8, 9, 11, 14, 17, 19, 19, 17, 14, 11, 9}

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestTheWaterRunsThroughTheMonthMeans(t *testing.T) {
	// The middle of a 30 day month is between its 15th and 16th; of a 31 day month, the
	// middle of the 16th.
	if got := uk.On(day("2025-07-16")); math.Abs(got-19) > 1e-9 {
		t.Errorf("mid July %v", got)
	}
	if got := uk.On(day("2025-06-15")); !(got > 16.9 && got < 17.1) {
		t.Errorf("mid June %v", got)
	}
	// Between the middles it moves in a straight line and never jumps a day to the next.
	prev := uk.On(day("2025-01-01"))
	for d := day("2025-01-02"); d.Year() == 2025; d = d.AddDate(0, 0, 1) {
		c := uk.On(d)
		if math.Abs(c-prev) > 0.2 || c < 8-1e-9 || c > 19+1e-9 {
			t.Fatalf("%s: %v after %v", d.Format("2006-01-02"), c, prev)
		}
		prev = c
	}
	// December runs into January.
	if got := uk.On(day("2025-12-31")); !(got > 8.4 && got < 8.6) {
		t.Errorf("new year's eve %v", got)
	}
}

func TestYearCheck(t *testing.T) {
	bad := uk
	bad[6] = 40
	if err := bad.Check(); err == nil || !strings.Contains(err.Error(), "month 7") {
		t.Errorf("%v", err)
	}
	bad[6] = math.NaN()
	if bad.Check() == nil {
		t.Error("NaN")
	}
}

func TestDayFollowsTheCurve(t *testing.T) {
	p, _ := species.Find("pacific")
	// At its best a year of days closes the same share as the yearly K.
	mm := 20.0
	for i := 0; i < 365; i++ {
		mm = growth.Day(p, mm, p.Best)
	}
	want := p.LInf - (p.LInf-20)*math.Exp(-p.K)
	if math.Abs(mm-want) > 1e-9 {
		t.Errorf("a year at its best: %v, want %v", mm, want)
	}
	if growth.Day(p, 30, p.Low) != 30 || growth.Day(p, p.LInf, p.Best) != p.LInf {
		t.Error("growth where there should be none")
	}
}

func TestGrow(t *testing.T) {
	p, _ := species.Find("pacific")
	points, err := growth.Grow(p, 12, day("2025-04-01"), uk.On, 730)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 731 || points[0].Length != 12 || !points[730].Day.Equal(day("2027-04-01")) {
		t.Fatalf("%d points, first %+v", len(points), points[0])
	}
	for i := 1; i < len(points); i++ {
		if points[i].Length < points[i-1].Length {
			t.Fatalf("it shrank on %v", points[i].Day)
		}
	}
	at, err := growth.Reaches(points, p.Market)
	if err != nil || !at.Day.Equal(day("2026-08-15")) {
		t.Errorf("market on %v %v", at.Day, err)
	}
	if _, err := growth.Reaches(points, 150); !errors.Is(err, growth.ErrNever) {
		t.Errorf("%v", err)
	}
}

func TestGrowRefusals(t *testing.T) {
	p, _ := species.Find("pacific")
	for _, c := range []struct {
		mm   float64
		days int
		want string
	}{
		{0, 10, "starts above 0"},
		{170, 10, "under 160"},
		{10, 0, "1 to 3660 days"},
		{10, 4000, "1 to 3660 days"},
	} {
		if _, err := growth.Grow(p, c.mm, day("2025-01-01"), uk.On, c.days); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func TestLoggedPrefersTheLog(t *testing.T) {
	w := growth.Logged(map[time.Time]float64{day("2025-07-16"): 23}, uk)
	if w(day("2025-07-16").Add(15*time.Hour)) != 23 || math.Abs(w(day("2025-07-17"))-uk.On(day("2025-07-17"))) > 1e-12 {
		t.Error("logged water")
	}
}
