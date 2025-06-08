package spawning_test

import (
	"errors"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/spawning"
	"github.com/craftbyte-dev/cultchworks/species"
)

var jan1 = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func pacific(t *testing.T) species.Species {
	t.Helper()
	s, err := species.Find("pacific")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// days gives a mean for each day from the new year, from a function of the day's number.
func days(n int, c func(i int) float64) []spawning.Day {
	out := make([]spawning.Day, n)
	for i := range out {
		out[i] = spawning.Day{Day: jan1.AddDate(0, 0, i), C: c(i)}
	}
	return out
}

func TestRipeOnTheDayTheDegreeDaysAreIn(t *testing.T) {
	// 20.5 C gives a Pacific oyster 10 degree days a day over its 10.5, so the 600 are in
	// on the sixtieth day, 29 February.
	season, err := spawning.Follow(pacific(t), days(90, func(int) float64 { return 20.5 }))
	if err != nil {
		t.Fatal(err)
	}
	if want := jan1.AddDate(0, 0, 59); !season.Ripe.Equal(want) {
		t.Errorf("ripe on %s", season.Ripe)
	}
	if season.DegreeDays[58] != 590 || season.DegreeDays[89] != 900 {
		t.Errorf("%v %v", season.DegreeDays[58], season.DegreeDays[89])
	}
	// Warm water before it is ripe does not count to a spell.
	if len(season.Spells) != 1 || !season.Spells[0].From.Equal(season.Ripe) || season.Spells[0].Days() != 31 {
		t.Errorf("%+v", season.Spells)
	}
}

func TestColdWaterGivesNothing(t *testing.T) {
	season, _ := spawning.Follow(pacific(t), days(365, func(int) float64 { return 10.5 }))
	if !season.Ripe.IsZero() || season.DegreeDays[364] != 0 || len(season.Spells) != 0 {
		t.Errorf("%+v", season)
	}
}

func TestASpellNeedsItsRunOfDays(t *testing.T) {
	// Ripe from the start, then two warm days, a cool one, three warm and a cool one,
	// then four warm to the end.
	pattern := []float64{30, 30, 30, 18, 18, 17, 18, 18, 18, 17.9, 19, 19, 19, 19}
	s := pacific(t)
	s.Ripen = 1
	season, _ := spawning.Follow(s, days(len(pattern), func(i int) float64 { return pattern[i] }))
	var got []string
	for _, x := range season.Spells {
		got = append(got, x.From.Format("01-02")+".."+x.To.Format("01-02"))
	}
	if len(got) != 3 || got[0] != "01-01..01-05" || got[1] != "01-07..01-09" || got[2] != "01-11..01-14" {
		t.Errorf("%v", got)
	}
}

// A day with no reading gives no degree days and breaks a spell.
func TestAGapBreaksASpell(t *testing.T) {
	s := pacific(t)
	all := days(20, func(int) float64 { return 25 })
	gapped := append(append([]spawning.Day(nil), all[:12]...), all[16:]...)
	season, _ := spawning.Follow(s, gapped)
	if season.Missing != 4 || season.DegreeDays[len(gapped)-1] != 16*14.5 {
		t.Errorf("%d missing, %v", season.Missing, season.DegreeDays[len(gapped)-1])
	}
	s.Ripen = 0
	season, _ = spawning.Follow(s, gapped)
	if len(season.Spells) != 2 || season.Spells[0].Days() != 12 || season.Spells[1].Days() != 4 {
		t.Errorf("%+v", season.Spells)
	}
	// Two days on the far side of the gap are not a run.
	season, _ = spawning.Follow(s, append(append([]spawning.Day(nil), all[:12]...), all[18:]...))
	if len(season.Spells) != 1 {
		t.Errorf("%+v", season.Spells)
	}
}

func TestDaysAreSorted(t *testing.T) {
	daily := map[time.Time]float64{jan1.AddDate(0, 0, 2): 3, jan1: 1, jan1.AddDate(0, 0, 1): 2}
	got := spawning.Days(daily)
	if len(got) != 3 || got[0].C != 1 || got[2].C != 3 {
		t.Errorf("%v", got)
	}
	if _, err := spawning.Follow(pacific(t), nil); !errors.Is(err, spawning.ErrNoDays) {
		t.Error(err)
	}
}

// Every species ripens in a warm enough year, and none ripens in water at its threshold.
func TestEverySpeciesCanRipen(t *testing.T) {
	for _, s := range species.All() {
		if !(s.Ripen > 0) || s.RipenAbove >= s.Spawns {
			t.Errorf("%s: ripens after %v above %v, spawns at %v", s.Key, s.Ripen, s.RipenAbove, s.Spawns)
		}
		warm, _ := spawning.Follow(s, days(365, func(int) float64 { return s.Spawns + 1 }))
		cold, _ := spawning.Follow(s, days(365, func(int) float64 { return s.RipenAbove }))
		if warm.Ripe.IsZero() || len(warm.Spells) == 0 || !cold.Ripe.IsZero() {
			t.Errorf("%s: %v %v", s.Key, warm.Ripe, cold.Ripe)
		}
	}
}
