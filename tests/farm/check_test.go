package farm_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/farm"
)

func TestTheExampleIsClean(t *testing.T) {
	if ps := farm.Check(example(t)); len(ps) != 0 {
		t.Errorf("%v", ps)
	}
}

func good() farm.Farm {
	return farm.Farm{Name: "A", Areas: []farm.Area{{Name: "Bay", Class: "A", Trestles: 10, PerTrestle: 6},
		{Name: "Creek", Class: "C"}}, Lots: []farm.Lot{{ID: "L1", Species: "pacific", Area: "Bay", Placed: "2024-04-10",
		Count: 1000, Size: 12, Events: []farm.Event{
			{On: "2024-07-02", Kind: farm.Grade, Count: 900, Size: 80},
			{On: "2024-09-01", Kind: farm.Move, Area: "Creek"},
			{On: "2024-11-01", Kind: farm.Harvest, Count: 100, Kg: 8.5},
		}}}}
}

func TestCheckFindsEach(t *testing.T) {
	if ps := farm.Check(good()); len(ps) != 0 {
		t.Fatalf("the good record has %v", ps)
	}
	for want, spoil := range map[string]func(*farm.Farm){
		"farm: the farm has no name":                         func(f *farm.Farm) { f.Name = "" },
		"area 2: the area has no name":                       func(f *farm.Farm) { f.Areas[1].Name = "" },
		`area "Bay": a second area has this name`:            func(f *farm.Farm) { f.Areas[1].Name = "Bay" },
		`area "Bay": class "D" is not A, B, C`:               func(f *farm.Farm) { f.Areas[0].Class = "D" },
		`area "Bay": give trestles and bags_per_trestle`:     func(f *farm.Farm) { f.Areas[0].PerTrestle = 0 },
		"lot 1: the lot has no id":                           func(f *farm.Farm) { f.Lots[0].ID = "" },
		"lot L1: a second lot has this id":                   func(f *farm.Farm) { f.Lots = append(f.Lots, f.Lots[0]) },
		`lot L1: species "whelk" is not one`:                 func(f *farm.Farm) { f.Lots[0].Species = "whelk" },
		`lot L1: area "Sound" is not in the record`:          func(f *farm.Farm) { f.Lots[0].Area = "Sound" },
		`lot L1: placed "spring" is not a day`:               func(f *farm.Farm) { f.Lots[0].Placed = "spring" },
		"lot L1: the lot must hold at least one animal":      func(f *farm.Farm) { f.Lots[0].Count = 0 },
		"lot L1: a Pacific oyster is above 0 and under":      func(f *farm.Farm) { f.Lots[0].Size = 200 },
		`lot L1 event 1: on "July" is not a day`:             func(f *farm.Farm) { f.Lots[0].Events[0].On = "July" },
		"lot L1 event 2: 2024-06-01 comes before 2024-07-02": func(f *farm.Farm) { f.Lots[0].Events[1].On = "2024-06-01" },
		"lot L1 event 1: 2024-01-01 comes before 2024-04-10": func(f *farm.Farm) { f.Lots[0].Events[0].On = "2024-01-01" },
		"lot L1 event 1: a grade keeps 0 to the 1000 alive":  func(f *farm.Farm) { f.Lots[0].Events[0].Count = 1001 },
		"lot L1 event 1: a Pacific oyster is above 0":        func(f *farm.Farm) { f.Lots[0].Events[0].Size = 0 },
		`lot L1 event 2: area "Sound" is not in the record`:  func(f *farm.Farm) { f.Lots[0].Events[1].Area = "Sound" },
		"lot L1 event 2: the lot is already in Bay":          func(f *farm.Farm) { f.Lots[0].Events[1].Area = "Bay" },
		"lot L1 event 3: a harvest takes 1 to the 900 alive": func(f *farm.Farm) { f.Lots[0].Events[2].Count = 901 },
		"lot L1 event 3: a harvest gives its weight in kg":   func(f *farm.Farm) { f.Lots[0].Events[2].Kg = 0 },
		"lot L1 event 3: 170 g each is far from the 85 g":    func(f *farm.Farm) { f.Lots[0].Events[2].Kg = 17 },
		`lot L1 event 2: kind "sold" is not grade, move`:     func(f *farm.Farm) { f.Lots[0].Events[1].Kind = "sold" },
	} {
		f := good()
		f.Areas = append([]farm.Area(nil), f.Areas...)
		f.Lots = append([]farm.Lot(nil), f.Lots...)
		f.Lots[0].Events = append([]farm.Event(nil), f.Lots[0].Events...)
		spoil(&f)
		ps := farm.Check(f)
		found := false
		for _, p := range ps {
			if strings.HasPrefix(p.String(), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("want %q, got %v", want, ps)
		}
	}
}

func TestCheckLossFollowsTheCount(t *testing.T) {
	f := good()
	f.Lots[0].Events = append(f.Lots[0].Events, farm.Event{On: "2024-12-01", Kind: farm.Loss, Count: 801})
	ps := farm.Check(f)
	if len(ps) != 1 || ps[0].String() != "lot L1 event 4: a loss takes 1 to the 800 alive, not 801" {
		t.Errorf("%v", ps)
	}
}

func TestAdvice(t *testing.T) {
	f := good()
	// Harvested from class C after the move, and left at market size since July.
	ps := farm.Advice(f, day("2024-12-31"))
	if len(ps) != 2 || ps[0].String() != "lot L1: harvested on 2024-11-01 from Creek, class C" ||
		ps[1].String() != "lot L1: 800 at market size, not graded for 182 days" {
		t.Fatalf("%v", ps)
	}
	// Over a year with nothing recorded.
	ps = farm.Advice(f, day("2025-11-02"))
	if len(ps) != 3 || ps[0].String() != "lot L1: nothing recorded since 2024-11-01, over a year" {
		t.Fatalf("%v", ps)
	}
	// Before anything happened there is nothing to say, and a lot not yet placed is skipped.
	if ps := farm.Advice(f, day("2024-04-10")); len(ps) != 0 {
		t.Errorf("%v", ps)
	}
	if ps := farm.Advice(f, day("2024-01-01")); len(ps) != 0 {
		t.Errorf("%v", ps)
	}
}
