package crew_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/crew"
)

func TestShed(t *testing.T) {
	s := crew.Shed{Oysters: 120000, Machine: 15000, People: 4, Rate: 3000}
	if s.Pace() != 12000 || s.Hours() != 10 || s.MachineBound() || math.Abs(s.Idle()-0.2) > 1e-12 {
		t.Errorf("%v %v %v %v", s.Pace(), s.Hours(), s.MachineBound(), s.Idle())
	}
	// A fifth pair of hands and the machine is the limit.
	s.People = 5
	if s.Pace() != 15000 || s.Hours() != 8 || !s.MachineBound() || s.Idle() != 0 {
		t.Errorf("%v %v %v %v", s.Pace(), s.Hours(), s.MachineBound(), s.Idle())
	}
	s.People = 10
	if s.Pace() != 15000 || math.Abs(s.Idle()-0.5) > 1e-12 {
		t.Errorf("%v %v", s.Pace(), s.Idle())
	}
}

var t0 = time.Date(2025, 3, 3, 0, 0, 0, 0, time.UTC)

func slot(from, to float64) crew.Slot {
	return crew.Slot{From: t0.Add(time.Duration(from * float64(time.Hour))), To: t0.Add(time.Duration(to * float64(time.Hour)))}
}

func TestFill(t *testing.T) {
	slots := []crew.Slot{slot(8, 11), slot(20, 21), slot(32, 35.5), slot(56, 60)}
	// The one hour slot is too short to bother with.
	us, left := crew.Fill(slots, 5, 2)
	if left != 0 || len(us) != 2 || us[0].Hours != 3 || us[1].Hours != 2 || !us[1].From.Equal(t0.Add(32*time.Hour)) {
		t.Fatalf("%+v %v", us, left)
	}
	if done := crew.Done(us); !done.Equal(t0.Add(34 * time.Hour)) {
		t.Errorf("%v", done)
	}
	// Taking every slot, the short one counts.
	us, left = crew.Fill(slots, 5, 0)
	if len(us) != 3 || us[1].Hours != 1 || us[2].Hours != 1 {
		t.Fatalf("%+v %v", us, left)
	}
	// More work than slots leaves hours over.
	us, left = crew.Fill(slots, 20, 2)
	if len(us) != 3 || math.Abs(left-9.5) > 1e-9 {
		t.Fatalf("%+v %v", us, left)
	}
	if us, left := crew.Fill(nil, 3, 0); len(us) != 0 || left != 3 || !crew.Done(us).IsZero() {
		t.Errorf("%+v %v", us, left)
	}
	if us, left := crew.Fill(slots, 0, 0); len(us) != 0 || left != 0 {
		t.Errorf("%+v %v", us, left)
	}
}
