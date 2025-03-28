package classify_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/classify"
)

func repeat(v float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func TestOfAtTheLimits(t *testing.T) {
	for _, c := range []struct {
		results []float64
		want    string
	}{
		{append(repeat(230, 8), 700, 700), "A"}, // exactly 80% under, none over 700
		{append(repeat(230, 8), 700, 701), "B"}, // one over A's ceiling
		{append(repeat(230, 7), 700, 700, 700), "B"},
		{append(repeat(4600, 9), 46000), "B"}, // exactly 90% under 4600
		{append(repeat(4600, 8), 46000, 46000), "C"},
		{append(repeat(10, 9), 46001), "prohibited"},
		{nil, "prohibited"},
		{[]float64{18}, "A"},
	} {
		if got := classify.Of(c.results); got.Name != c.want {
			t.Errorf("%v: %s, want %s", c.results, got.Name, c.want)
		}
	}
}

func TestRead(t *testing.T) {
	rs, err := classify.Read(strings.NewReader("Date,Area,EColi\n2024-11-06,Bay 3,<18\n2024-12-02, Creek ,2400\n"))
	if err != nil || len(rs) != 2 || rs[0].EColi != 18 || rs[1].Area != "Creek" {
		t.Errorf("%+v %v", rs, err)
	}
	for text, want := range map[string]string{
		"":                                     "empty",
		"date,area\n":                          "no ecoli column",
		"date,area,ecoli\n":                    "no results",
		"date,area,ecoli\n6/11/24,a,1\n":       "line 2",
		"date,area,ecoli\n2024-11-06,,1\n":     "no area",
		"date,area,ecoli\n2024-11-06,a,lots\n": "not an E. coli result",
		"date,area,ecoli\n2024-11-06,a,-5\n":   "not an E. coli result",
		"date,area,ecoli\n2024-11-06,a,1\n\n2024-11-07,a,x\n": "line 4",
	} {
		if _, err := classify.Read(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func day(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestWindowKeepsTheYearsBeforeTheDay(t *testing.T) {
	r := func(d, area string, v float64) classify.Result {
		return classify.Result{Day: day(d), Area: area, EColi: v}
	}
	// The day three years before is outside, the day itself inside, the day after outside.
	all := []classify.Result{r("2022-02-28", "x", 5000), r("2022-03-01", "x", 100), r("2025-02-28", "x", 200),
		r("2025-03-01", "x", 90000), r("2024-01-01", "y", 300)}
	areas := classify.Window(all, day("2025-02-28"), 3)
	if len(areas) != 2 || areas[0].Name != "x" || len(areas[0].Results) != 2 || areas[0].Class.Name != "A" ||
		areas[0].Worst.EColi != 200 || areas[1].Class.Name != "B" || areas[1].Under[0] != 0 {
		t.Errorf("%+v", areas)
	}
}

func TestTheExampleResults(t *testing.T) {
	fh, err := os.Open("../../examples/ecoli-results.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	all, err := classify.Read(fh)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range classify.Window(all, day("2025-02-28"), 3) {
		got = append(got, a.Name+" "+a.Class.Name)
	}
	if strings.Join(got, ", ") != "Bay 3 A, Creek B, Outfall C" {
		t.Errorf("%v", got)
	}
}
