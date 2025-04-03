package toxins_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/toxins"
)

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func read(t *testing.T, text string) []toxins.Result {
	t.Helper()
	rs, err := toxins.Read(strings.NewReader("date,area,toxin,result\n" + text))
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func TestFind(t *testing.T) {
	if x, ok := toxins.Find(" psp"); !ok || x.Limit != 800 {
		t.Errorf("%+v %v", x, ok)
	}
	if x, ok := toxins.Find("ASP"); !ok || x.Limit != 20 || x.Unit != "mg/kg" {
		t.Errorf("%+v %v", x, ok)
	}
	if _, ok := toxins.Find("NSP"); ok {
		t.Error("found a group never tested for")
	}
}

func TestRead(t *testing.T) {
	rs := read(t, "2024-07-22,Bay 3,DSP,443\n2024-07-15,Bay 3,dsp,<LOD\n\n2024-07-29,Bay 3,ASP,nd\n")
	if len(rs) != 3 || !rs[0].Day.Equal(day("2024-07-15")) || rs[0].Detected || rs[1].Value != 443 ||
		!rs[1].Detected || rs[1].Toxin.Name != "DSP" || !rs[1].Over() || rs[2].Toxin.Name != "ASP" {
		t.Fatalf("%+v", rs)
	}
	// Exactly the limit is not over it.
	if rs := read(t, "2024-01-01,A,ASP,20\n"); rs[0].Over() {
		t.Error("20 mg/kg is at the limit, not over it")
	}
}

func TestReadRefuses(t *testing.T) {
	for text, why := range map[string]string{
		"":                                       "empty",
		"date,area,toxin,result\n":               "no results",
		"date,area,result\n2024-01-01,A,1\n":     "no toxin column",
		"date,area,toxin,result\nsoon,A,ASP,1\n": "line 2",
		"date,area,toxin,result\n2024-01-01,,ASP,1\n":      "area is blank",
		"date,area,toxin,result\n2024-01-01,A,NSP,1\n":     "not ASP, PSP or DSP",
		"date,area,toxin,result\n\n2024-01-01,A,PSP,-1\n":  "line 3: \"-1\" is not a result in µg STX eq/kg",
		"date,area,toxin,result\n2024-01-01,A,ASP,trace\n": "is not a result",
		"date,area,toxin,result\n2024-01-01,A,ASP,NaN\n":   "is not a result",
		"date,area,toxin,result\n2024-01-01,A,ASP,90000\n": "is not a result",
		"date,area,toxin,result\n2024-01-01,A,ASP\n":       "is not a result",
	} {
		_, err := toxins.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v, want %q", text, err, why)
		}
	}
}

const week = 7 * 24 * time.Hour

func TestClosures(t *testing.T) {
	rs := read(t, `2024-05-01,Creek,PSP,300
2024-05-07,Creek,PSP,1028
2024-05-14,Creek,PSP,1280
2024-05-21,Creek,PSP,503
2024-05-24,Creek,PSP,<LOD
2024-05-28,Creek,PSP,<LOD
2024-06-04,Creek,PSP,<LOD
2024-05-14,Bay 3,PSP,<LOD
`)
	cs := toxins.Closures(rs, week)
	// The clear result three days after the first is too soon; the one a week after opens it.
	if len(cs) != 1 || cs[0].Area != "Creek" || !cs[0].From.Equal(day("2024-05-07")) ||
		!cs[0].To.Equal(day("2024-05-28")) || cs[0].Peak.Value != 1280 || !cs[0].Open() {
		t.Fatalf("%+v", cs)
	}
}

func TestClosuresRestartTheClearRun(t *testing.T) {
	// A result over the limit between two clear ones starts the count again.
	rs := read(t, `2024-07-15,Bay 3,DSP,280
2024-07-22,Bay 3,DSP,100
2024-07-29,Bay 3,DSP,170
2024-08-05,Bay 3,DSP,88
2024-08-09,Bay 3,DSP,40
`)
	cs := toxins.Closures(rs, week)
	if len(cs) != 1 || cs[0].Open() || cs[0].Peak.Value != 280 {
		t.Fatalf("%+v", cs)
	}
	if got := toxins.Closures(rs, 4*24*time.Hour); len(got) != 1 || !got[0].To.Equal(day("2024-08-09")) {
		t.Fatalf("%+v", got)
	}
}

func TestClosuresKeepToxinsApart(t *testing.T) {
	// Clear PSP results do not open an area shut for DSP, and the two shut it separately.
	rs := read(t, `2024-07-01,Bay 3,DSP,200
2024-07-01,Bay 3,PSP,900
2024-07-08,Bay 3,PSP,<LOD
2024-07-15,Bay 3,PSP,<LOD
2024-07-15,Bay 3,DSP,170
`)
	cs := toxins.Closures(rs, week)
	if len(cs) != 2 || cs[0].Toxin.Name != "DSP" || cs[0].Open() || cs[1].Toxin.Name != "PSP" ||
		!cs[1].To.Equal(day("2024-07-15")) {
		t.Fatalf("%+v", cs)
	}
	if shut := toxins.Shut(cs, day("2024-07-10")); len(shut) != 2 {
		t.Errorf("%+v", shut)
	}
	if shut := toxins.Shut(cs, day("2024-07-15")); len(shut) != 1 || shut[0].Toxin.Name != "DSP" {
		t.Errorf("%+v", shut)
	}
	if shut := toxins.Shut(cs, day("2024-06-30")); len(shut) != 0 {
		t.Errorf("%+v", shut)
	}
}

func TestAreasAndLatest(t *testing.T) {
	rs := read(t, `2024-07-01,Creek,ASP,1.5
2024-07-02,Bay 3,ASP,<LOD
2024-07-08,Creek,ASP,4.5
2024-07-08,Creek,DSP,20
`)
	if a := toxins.Areas(rs); strings.Join(a, "|") != "Creek|Bay 3" {
		t.Errorf("%v", a)
	}
	l := toxins.Latest(rs, "Creek", day("2024-07-05"))
	if l[0].Value != 1.5 || l[1].Area != "" || l[2].Area != "" {
		t.Errorf("%+v", l)
	}
	l = toxins.Latest(rs, "Creek", day("2024-07-08"))
	if l[0].Value != 4.5 || l[2].Value != 20 {
		t.Errorf("%+v", l)
	}
}
