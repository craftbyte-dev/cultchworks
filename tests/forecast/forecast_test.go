package forecast_test

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/farm"
	"github.com/craftbyte-dev/cultchworks/forecast"
	"github.com/craftbyte-dev/cultchworks/growth"
)

var water = growth.Year{8, 8, 9, 11, 14, 17, 19, 19, 17, 14, 11, 9}

func day(s string) time.Time {
	d, err := time.Parse(farm.DateLayout, s)
	if err != nil {
		panic(err)
	}
	return d
}

func example(t *testing.T) farm.Farm {
	t.Helper()
	fh, err := os.Open("../../examples/saltings.json")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	f, err := farm.Read(fh)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLeft(t *testing.T) {
	if got := forecast.Left(1000, 0.2, 365*24*time.Hour); math.Abs(got-800) > 1e-9 {
		t.Errorf("%v", got)
	}
	if got := forecast.Left(1000, 0.2, 0); got != 1000 {
		t.Errorf("%v", got)
	}
	if got := forecast.Left(1000, 0, 1000*time.Hour); got != 1000 {
		t.Errorf("%v", got)
	}
}

func TestFor(t *testing.T) {
	on := day("2025-01-31")
	rs, err := forecast.For(example(t), water.On, on, 540, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	// Eight lots alive: the first was graded to market long ago and is ready on the day.
	if len(rs) != 8 {
		t.Fatalf("%d", len(rs))
	}
	if rs[0].Lot.ID != "B23-05" || !rs[0].Day.Equal(on) || math.Abs(rs[0].Count-1300) > 1e-9 {
		t.Errorf("%+v", rs[0])
	}
	for i, r := range rs {
		if i > 0 && !r.Day.IsZero() && r.Day.Before(rs[i-1].Day) {
			t.Errorf("out of order at %d", i)
		}
		if r.Now < r.Lot.On(on).Size {
			t.Errorf("%s shrank", r.Lot.ID)
		}
		if !r.Day.IsZero() && (r.Count > float64(r.Lot.On(on).Alive) || r.Kg <= 0) {
			t.Errorf("%+v", r)
		}
	}
	// Any lot that does not reach market in the forecast comes after every one that does.
	undated := false
	for _, r := range rs {
		if r.Day.IsZero() {
			undated = true
		} else if undated {
			t.Errorf("%s is dated after an undated lot", r.Lot.ID)
		}
	}
	// Over only a month, the small lots cannot make it.
	short, _ := forecast.For(example(t), water.On, on, 30, 0.1)
	if !short[len(short)-1].Day.IsZero() {
		t.Error("every lot reached market within a month")
	}
	if _, err := forecast.For(example(t), water.On, on, 10, 1); err == nil {
		t.Error("a total loss was taken")
	}
}

func TestMonths(t *testing.T) {
	rs := []forecast.Ready{
		{Day: day("2025-04-03"), Count: 100, Kg: 8},
		{Day: day("2025-04-28"), Count: 50, Kg: 4},
		{Day: day("2025-06-01"), Count: 10, Kg: 1},
		{},
	}
	ms := forecast.Months(rs)
	if len(ms) != 2 || ms[0].Lots != 2 || ms[0].Count != 150 || ms[0].Kg != 12 || !ms[1].Start.Equal(day("2025-06-01")) {
		t.Errorf("%+v", ms)
	}
}
