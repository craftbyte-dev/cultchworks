package sealog_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/sealog"
)

func TestRead(t *testing.T) {
	log, err := sealog.Read(strings.NewReader("Time,Temp_F\n2024-07-06 06:00,64.4\n\n2024-07-06 09:00,66.2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 || math.Abs(log[0].C-18) > 1e-9 || math.Abs(log[1].C-19) > 1e-9 {
		t.Errorf("%+v", log)
	}
	log, err = sealog.Read(strings.NewReader("site,time,temp\nbay3,2024-07-06 06:00,18 C\nbay3,2024-07-06 07:00,65F\n"))
	if err != nil || len(log) != 2 || math.Abs(log[1].C-18.333333333333332) > 1e-9 {
		t.Errorf("%+v %v", log, err)
	}
}

func TestReadRefusals(t *testing.T) {
	for text, want := range map[string]string{
		"":                                     "empty",
		"time,salinity\n":                      "temp_c, temp_f or temp",
		"time,temp_c\n":                        "no readings",
		"time,temp_c\n2024-07-06,18\n":         "line 2: \"2024-07-06\" is not a time",
		"time,temp_c\n2024-07-06 06:00,warm\n": "not a temperature",
		"time,temp\n2024-07-06 06:00,18\n":     "not a temperature",
		"time,temp_c\n2024-07-06 06:00,55\n":   "55.0 C is not the sea",
		"time,temp_c\n2024-07-06 06:00\n":      "short",
		"time,temp_c\n2024-07-06 06:00,18\n2024-07-06 06:00,18\n":     "line 3: 2024-07-06 06:00 does not come after",
		"time,temp_c\n2024-07-06 06:00,18\n\n\n2024-07-06 05:00,18\n": "line 5:",
		"\"time\n": "line 1",
	} {
		if _, err := sealog.Read(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func TestMonthsWeighByTheTimeEachReadingStandsFor(t *testing.T) {
	log, _ := sealog.Read(strings.NewReader("time,temp_c\n2024-01-31 12:00,10\n2024-01-31 18:00,14\n2024-02-01 00:00,6\n2024-02-01 01:00,8\n"))
	months := sealog.Months(log, 8, 12)
	if len(months) != 2 {
		t.Fatalf("%+v", months)
	}
	jan, feb := months[0], months[1]
	// 10 C for 6 h and 14 C for 6 h; then 6 C for an hour, and the last at 8 C for as long
	// as the one before it.
	if jan.Mean != 12 || jan.Hours != 12 || jan.Lo != 10 || jan.Hi != 14 || jan.Readings != 2 ||
		math.Abs(jan.DegreeDays-(2*6+6*6)/24.0) > 1e-12 {
		t.Errorf("january %+v", jan)
	}
	if feb.Hours != 2 || feb.Mean != 7 || feb.DegreeDays != 0 {
		t.Errorf("february %+v", feb)
	}
}

func TestGaps(t *testing.T) {
	log, _ := sealog.Read(strings.NewReader("time,temp_c\n2024-01-01 00:00,8\n2024-01-01 03:00,8\n2024-01-02 03:00,8\n"))
	gaps := sealog.Gaps(log, 12)
	if len(gaps) != 1 || gaps[0].Hours() != 24 || gaps[0].From.Hour() != 3 {
		t.Errorf("%+v", gaps)
	}
	if len(sealog.Gaps(log, 24)) != 0 {
		t.Error("a gap of exactly the limit")
	}
}

func TestTheExampleLog(t *testing.T) {
	fh, err := os.Open("../../examples/bay3-temps.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	log, err := sealog.Read(fh)
	if err != nil {
		t.Fatal(err)
	}
	months := sealog.Months(log, 8, 12)
	if len(months) != 12 || !(months[6].Mean > months[0].Mean+8) {
		t.Errorf("%+v", months)
	}
	hours := 0.0
	for _, m := range months {
		hours += m.Hours
	}
	// A leap year less the five days missing, which the reading before them stands 12 h of.
	if gaps := sealog.Gaps(log, 12); len(gaps) != 1 || hours != 366*24-5*24-3+12 {
		t.Errorf("gaps %+v hours %v", gaps, hours)
	}
}

func TestDaily(t *testing.T) {
	log, _ := sealog.Read(strings.NewReader("time,temp_c\n2024-01-01 00:00,8\n2024-01-01 12:00,10\n2024-01-02 00:00,7\n"))
	d := sealog.Daily(log)
	if len(d) != 2 || d[log[0].At] != 9 || d[log[2].At] != 7 {
		t.Errorf("%v", d)
	}
}
