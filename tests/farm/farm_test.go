package farm_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/farm"
)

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

func TestReadTheExample(t *testing.T) {
	f := example(t)
	if f.Name != "Saltings Oysters" || len(f.Areas) != 4 || len(f.Lots) != 8 {
		t.Fatalf("%s %d %d", f.Name, len(f.Areas), len(f.Lots))
	}
	a, ok := f.Area("Bay 3")
	if !ok || a.Bags() != 1260 || a.Class != "A" {
		t.Errorf("%+v", a)
	}
	if _, ok := f.Area("bay 3"); ok {
		t.Error("an area name is matched in any case")
	}
	l, ok := f.Lot("O24-05")
	if !ok || !l.PlacedOn().Equal(day("2024-05-06")) || len(l.Events) != 3 {
		t.Errorf("%+v", l)
	}
	if _, ok := f.Lot("X"); ok {
		t.Error("found a lot that is not there")
	}
}

func TestReadRefuses(t *testing.T) {
	for text, why := range map[string]string{
		"":                            "empty",
		"  \n":                        "empty",
		`{"farm": "A", "aeras": []}`:  `unknown field "aeras"`,
		"{\n\"farm\": \"A\",\n}":      "line 3",
		`{"farm": 3}`:                 "not a farm record",
		`{"farm": "A"} {"farm": "B"}`: "more after the record",
		`[1, 2]`:                      "not a farm record",
	} {
		_, err := farm.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v, want %q", text, err, why)
		}
	}
	big := `{"farm": "` + strings.Repeat("x", farm.MaxBytes) + `"}`
	if _, err := farm.Read(strings.NewReader(big)); err == nil || !strings.Contains(err.Error(), "larger than 8 MB") {
		t.Errorf("%v", err)
	}
}

func TestLotOn(t *testing.T) {
	l := farm.Lot{ID: "A", Area: "Bay 3", Placed: "2024-04-10", Count: 1000, Size: 12, Events: []farm.Event{
		{On: "2024-07-02", Kind: farm.Grade, Count: 900, Size: 36},
		{On: "2024-08-01", Kind: farm.Loss, Count: 50},
		{On: "2024-09-01", Kind: farm.Move, Area: "Creek"},
		{On: "2024-11-01", Kind: farm.Harvest, Count: 300, Kg: 24},
		{On: "2024-12-01", Kind: farm.Grade, Count: 520, Size: 70},
	}}
	s := l.On(day("2024-04-10"))
	if s.Alive != 1000 || s.Area != "Bay 3" || s.Size != 12 || s.Lost != 0 {
		t.Errorf("%+v", s)
	}
	s = l.On(day("2024-09-01"))
	if s.Alive != 850 || s.Lost != 150 || s.Area != "Creek" || s.Size != 36 || !s.Sized.Equal(day("2024-07-02")) {
		t.Errorf("%+v", s)
	}
	s = l.On(day("2025-01-01"))
	if s.Alive != 520 || s.Harvested != 300 || s.Kg != 24 || s.Lost != 180 || s.Size != 70 {
		t.Errorf("%+v", s)
	}
	if got := s.Survival(l.Count); got != 0.82 {
		t.Errorf("%v", got)
	}
	if (farm.State{}).Survival(0) != 0 {
		t.Error("an empty lot survived")
	}
}

func TestTheExampleAddsUp(t *testing.T) {
	// Every lot's stock is accounted for: alive, harvested, or lost.
	for _, l := range example(t).Lots {
		s := l.On(day("2025-12-31"))
		if s.Alive+s.Harvested+s.Lost != l.Count || s.Alive < 0 {
			t.Errorf("%s: %+v of %d", l.ID, s, l.Count)
		}
	}
}
