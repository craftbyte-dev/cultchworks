package bloom_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/bloom"
	"github.com/craftbyte-dev/cultchworks/toxins"
)

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func read(t *testing.T, text string) []bloom.Count {
	t.Helper()
	cs, err := bloom.Read(strings.NewReader("date,area,genus,cells\n" + text))
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestFindAndOver(t *testing.T) {
	g, ok := bloom.Find("pseudo-NITZSCHIA ")
	if !ok || g.Toxin != "ASP" || g.Trigger != 150000 {
		t.Fatalf("%+v %v", g, ok)
	}
	if _, ok := bloom.Find("Karenia"); ok {
		t.Error("found a genus not counted")
	}
	// The trigger itself is a trigger.
	d, _ := bloom.Find("Dinophysis")
	if !(bloom.Count{Genus: d, Cells: 100}).Over() || (bloom.Count{Genus: d, Cells: 80}).Over() {
		t.Error("Dinophysis triggers at 100 cells a litre")
	}
	// Every genus makes a toxin group the toxins package knows.
	for _, g := range bloom.Genera {
		if _, ok := toxins.Find(g.Toxin); !ok {
			t.Errorf("%s makes %q", g.Name, g.Toxin)
		}
	}
}

func TestRead(t *testing.T) {
	cs := read(t, "2024-07-08,Bay 3,Dinophysis,2160\n\n2024-07-01,Bay 3,dinophysis,1680\n")
	if len(cs) != 2 || !cs[0].Day.Equal(day("2024-07-01")) || cs[1].Cells != 2160 || cs[0].Genus.Name != "Dinophysis" {
		t.Fatalf("%+v", cs)
	}
}

func TestReadRefuses(t *testing.T) {
	for text, why := range map[string]string{
		"":                                  "empty",
		"date,area,genus,cells\n":           "no counts",
		"date,area,cells\n2024-01-01,A,1\n": "no genus column",
		"date,area,genus,cells\n1 May,A,Dinophysis,1\n":          "line 2",
		"date,area,genus,cells\n2024-01-01,,Dinophysis,1\n":      "area is blank",
		"date,area,genus,cells\n2024-01-01,A,Karenia,1\n":        "not a genus counted here",
		"date,area,genus,cells\n\n2024-01-01,A,Dinophysis,-20\n": "line 3: \"-20\" is not a count",
		"date,area,genus,cells\n2024-01-01,A,Dinophysis,many\n":  "is not a count",
		"date,area,genus,cells\n2024-01-01,A,Dinophysis,Inf\n":   "is not a count",
	} {
		_, err := bloom.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v, want %q", text, err, why)
		}
	}
}

func TestEpisodes(t *testing.T) {
	cs := read(t, `2024-06-17,Bay 3,Dinophysis,40
2024-06-24,Bay 3,Dinophysis,480
2024-06-24,Creek,Dinophysis,120
2024-07-01,Bay 3,Dinophysis,1680
2024-07-01,Bay 3,Alexandrium,60
2024-07-08,Bay 3,Dinophysis,1200
2024-07-08,Creek,Dinophysis,20
2024-07-15,Bay 3,Dinophysis,60
2024-07-22,Bay 3,Dinophysis,100
`)
	eps := bloom.Episodes(cs)
	if len(eps) != 4 {
		t.Fatalf("%+v", eps)
	}
	b := eps[0]
	if b.Area != "Bay 3" || !b.From.Equal(day("2024-06-24")) || !b.To.Equal(day("2024-07-08")) || b.Samples != 3 ||
		b.Peak.Cells != 1680 || b.Running {
		t.Errorf("%+v", b)
	}
	// The Creek's ends on its own count, not the Bay's, and other genera run apart.
	if c := eps[1]; c.Area != "Creek" || c.Samples != 1 || c.Running {
		t.Errorf("%+v", c)
	}
	if a := eps[2]; a.Genus.Name != "Alexandrium" || !a.Running {
		t.Errorf("%+v", a)
	}
	// A count back over the trigger starts a new run, still going at the end.
	if d := eps[3]; !d.From.Equal(day("2024-07-22")) || !d.Running {
		t.Errorf("%+v", d)
	}
}

func TestClosedAndTested(t *testing.T) {
	psp, _ := toxins.Find("PSP")
	dsp, _ := toxins.Find("DSP")
	alex, _ := bloom.Find("Alexandrium")
	e := bloom.Episode{Area: "Creek", Genus: alex, From: day("2024-04-23")}
	cs := []toxins.Closure{
		{Area: "Creek", Toxin: dsp, From: day("2024-04-30")},
		{Area: "Bay 3", Toxin: psp, From: day("2024-04-30")},
		{Area: "Creek", Toxin: psp, From: day("2024-04-20")},
		{Area: "Creek", Toxin: psp, From: day("2024-05-07")},
	}
	const days = 24 * time.Hour
	if c, ok := e.Closed(cs, 28*days); !ok || !c.From.Equal(day("2024-05-07")) {
		t.Errorf("%+v %v", c, ok)
	}
	if _, ok := e.Closed(cs, 13*days); ok {
		t.Error("a closure 14 days on is past a 13 day warning")
	}
	rs := []toxins.Result{
		{Area: "Creek", Toxin: psp, Day: day("2024-04-22")},
		{Area: "Creek", Toxin: dsp, Day: day("2024-04-24")},
		{Area: "Creek", Toxin: psp, Day: day("2024-04-30")},
	}
	if r, ok := e.Tested(rs, 7*days); !ok || !r.Day.Equal(day("2024-04-30")) {
		t.Errorf("%+v %v", r, ok)
	}
	if _, ok := e.Tested(rs, 6*days); ok {
		t.Error("a test 7 days on is past 6")
	}
}
