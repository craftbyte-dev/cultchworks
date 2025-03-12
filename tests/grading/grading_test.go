package grading_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/grading"
	"github.com/craftbyte-dev/cultchworks/species"
)

const head = "date,batch,grade,count,kg\n"

func TestRead(t *testing.T) {
	lots, err := grading.Read(strings.NewReader("Date, Batch ,Grade,Count,KG,notes\n2025-03-14,B1,1,10,1.2,ok\n\n2025-03-15,B1,Dead,2,0.05\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(lots) != 2 || lots[0].Grade != "1" || lots[0].Kg != 1.2 || lots[1].Grade != "dead" || lots[1].Line != 4 {
		t.Errorf("%+v", lots)
	}
}

func TestReadRefusals(t *testing.T) {
	for text, want := range map[string]string{
		"":                                    "empty",
		"date,batch,grade,count\n":            "no kg column",
		head:                                  "no rows",
		head + "14/03/2025,B1,1,10,1\n":       "line 2: \"14/03/2025\"",
		head + "2025-03-14,,1,10,1\n":         "batch and the grade",
		head + "2025-03-14,B1,1,ten,1\n":      "not a count",
		head + "2025-03-14,B1,1,-1,1\n":       "not a count",
		head + "2025-03-14,B1,1,10,heavy\n":   "not a weight",
		head + "2025-03-14,B1,1,0,1\n":        "of nothing",
		head + "2025-03-14,B1,1,1,1\n\n\"x\n": "line 4",
		head + "2025-03-14,B1,1,1,1\n\nx,y\n": "line 4:",
		"\"date\n":                            "line 1",
	} {
		if _, err := grading.Read(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func TestSumOrdersTheGrades(t *testing.T) {
	p, _ := species.Find("pacific")
	lots := []grading.Lot{{Grade: "dead", Count: 3, Kg: 0.1}, {Grade: "3", Count: 10, Kg: 0.8}, {Grade: "jumbo", Count: 1, Kg: 0.2},
		{Grade: "under", Count: 5, Kg: 0.2}, {Grade: "1", Count: 4, Kg: 0.5}, {Grade: "3", Count: 10, Kg: 0.76}}
	totals := grading.Sum(lots, p)
	var order []string
	for _, x := range totals {
		order = append(order, x.Grade)
	}
	if strings.Join(order, ",") != "1,3,jumbo,under,dead" {
		t.Errorf("order %v", order)
	}
	if totals[1].Count != 20 || math.Abs(totals[1].Mean()-78) > 1e-9 || (grading.Total{}).Mean() != 0 {
		t.Errorf("%+v", totals[1])
	}
}

func TestBounds(t *testing.T) {
	p, _ := species.Find("pacific")
	for grade, want := range map[string][2]float64{"1": {110, -1}, "2": {85, 110}, "4": {50, 70}} {
		lo, hi, ok := grading.Bounds(p, grade)
		if !ok || lo != want[0] || hi != want[1] {
			t.Errorf("%s: %v %v %v", grade, lo, hi, ok)
		}
	}
	if _, _, ok := grading.Bounds(p, "under"); ok {
		t.Error("under is no size")
	}
}

func TestTheExampleSheet(t *testing.T) {
	fh, err := os.Open("../../examples/b24-07-grading.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	lots, err := grading.Read(fh)
	if err != nil || len(lots) != 72 {
		t.Fatalf("%d lots %v", len(lots), err)
	}
	p, _ := species.Find("pacific")
	for _, x := range grading.Sum(lots, p) {
		if lo, hi, ok := grading.Bounds(p, x.Grade); ok && (x.Mean() < lo || (hi > 0 && x.Mean() >= hi)) {
			t.Errorf("grade %s averages %v", x.Grade, x.Mean())
		}
	}
}
