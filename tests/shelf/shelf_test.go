package shelf_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/shelf"
	"github.com/craftbyte-dev/cultchworks/species"
)

func find(t *testing.T, key string) species.Species {
	t.Helper()
	s, err := species.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestDays(t *testing.T) {
	p := find(t, "pacific")
	near(t, "at the reference", shelf.Days(p, 4), 12, 1e-12)
	near(t, "ten degrees warmer", shelf.Days(p, 14), 12/2.5, 1e-12)
	near(t, "ten degrees colder", shelf.Days(p, -6), 30, 1e-12)
	// Every species has a life, and mussels keep the shortest.
	for _, s := range species.All() {
		if shelf.Base[s.Key] <= 0 {
			t.Errorf("%s has no shelf life", s.Key)
		}
		if shelf.Days(s, 4) < shelf.Days(find(t, "mussel"), 4) {
			t.Errorf("%s keeps less than mussels", s.Key)
		}
	}
}

var t0 = time.Date(2025, 3, 10, 6, 0, 0, 0, time.UTC)

func TestUsed(t *testing.T) {
	p := find(t, "pacific")
	rs := []shelf.Reading{{At: t0, Temp: 4}, {At: t0.Add(72 * time.Hour), Temp: 14}}
	// Three days at 4 C use a quarter; two at 14 C use 2/4.8.
	near(t, "used", shelf.Used(p, rs, t0.Add(120*time.Hour)), 0.25+2/4.8, 1e-12)
	// The end before the last reading adds nothing for it.
	near(t, "cut short", shelf.Used(p, rs, t0.Add(72*time.Hour)), 0.25, 1e-12)
	near(t, "nothing logged", shelf.Used(p, nil, t0), 0, 0)
	near(t, "left", shelf.Left(p, 0.25, 4), 9, 1e-12)
	near(t, "none left", shelf.Left(p, 1.3, 4), 0, 0)
}
