package depuration_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/depuration"
	"github.com/craftbyte-dev/cultchworks/species"
)

// FuzzReadLog reads any text as a tank log and follows a cycle through it for every
// species: the time counted is never more than the cycle nor the time logged.
func FuzzReadLog(f *testing.F) {
	if data, err := os.ReadFile("../../examples/tank-log.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("time,temp,salinity\n2025-04-07 08:00,10,30\n2025-04-07 09:00,25,30\n2025-04-07 10:00,10,30\n")
	f.Add("salinity,time,temp\n30,2025-04-07 08:00,nan\n")
	f.Fuzz(func(t *testing.T, text string) {
		log, err := depuration.ReadLog(strings.NewReader(text))
		if err != nil || len(log) == 0 {
			return
		}
		span := log[len(log)-1].At.Sub(log[0].At).Hours()
		for _, s := range species.All() {
			run := depuration.Follow(log, s, depuration.Hours, time.Hour)
			if run.Counted < 0 || run.Counted > depuration.Hours || run.Counted > span+1e-9 {
				t.Fatalf("%s: counted %v of a %v h log", s.Key, run.Counted, span)
			}
			if !run.Ready.IsZero() && run.Ready.Before(run.Start) {
				t.Fatalf("%s: ready before it started", s.Key)
			}
		}
	})
}
