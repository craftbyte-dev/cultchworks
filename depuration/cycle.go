package depuration

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Reading is one reading of a tank's probe.
type Reading struct {
	At       time.Time
	Temp     float64 // degrees C
	Salinity float64
}

// TimeLayout is how a tank log writes its times.
const TimeLayout = "2006-01-02 15:04"

// MaxReadings is the most readings a log may hold, a year at one a minute.
const MaxReadings = 530000

// ReadLog reads a tank log: a CSV of time, temp and salinity, each reading after the last.
func ReadLog(r io.Reader) ([]Reading, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the tank log is empty")
	}
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"time", "temp", "salinity"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("the tank log has no %s column", need)
		}
	}
	var out []Reading
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		field := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		at, err := time.Parse(TimeLayout, field("time"))
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a time like 2025-04-07 08:00", line, field("time"))
		}
		temp, err := strconv.ParseFloat(field("temp"), 64)
		if err != nil || !(temp >= -2 && temp <= 40) {
			return nil, fmt.Errorf("line %d: %q is not a water temperature in C", line, field("temp"))
		}
		sal, err := strconv.ParseFloat(field("salinity"), 64)
		if err != nil || !(sal >= 0 && sal <= 45) {
			return nil, fmt.Errorf("line %d: %q is not a practical salinity", line, field("salinity"))
		}
		if n := len(out); n > 0 && !at.After(out[n-1].At) {
			return nil, fmt.Errorf("line %d: %s does not come after %s", line, at.Format(TimeLayout),
				out[n-1].At.Format(TimeLayout))
		}
		if len(out) == MaxReadings {
			return nil, fmt.Errorf("the tank log has more than %d readings", MaxReadings)
		}
		out = append(out, Reading{At: at, Temp: temp, Salinity: sal})
	}
	if len(out) == 0 {
		return nil, errors.New("the tank log has a heading but no readings")
	}
	return out, nil
}

// Breach is a stretch the water was out of bounds for the species. The animals stop
// pumping, so the cycle starts again once the water is back.
type Breach struct {
	From, To time.Time // To is the first reading back in bounds, zero if none came
	// The coldest, warmest and freshest readings in the breach.
	Coldest, Warmest, Freshest float64
}

// Gap is a stretch between two readings longer than the log allows. The water may have
// been fine, but nothing shows it, so the time does not count.
type Gap struct{ From, To time.Time }

// Run is what a log shows of one cycle.
type Run struct {
	// Start is when the clock last started: the first reading, or the end of the last breach.
	Start time.Time
	// Counted is the logged time in bounds since Start, hours, up to the cycle.
	Counted float64
	// Ready is when the cycle was done, zero if the log ends first.
	Ready    time.Time
	Breaches []Breach
	Gaps     []Gap
}

// In says whether a reading lies in the bounds a species purifies in.
func In(r Reading, s species.Species) bool {
	return r.Temp >= s.Depurate && r.Temp <= Warmest && r.Salinity >= s.DepurateSalinity
}

// Follow follows a log until the species has had hours of water in bounds since the last
// breach. Time between readings further apart than gap is not counted.
func Follow(log []Reading, s species.Species, hours float64, gap time.Duration) Run {
	var run Run
	open := -1
	if In(log[0], s) {
		run.Start = log[0].At
	} else {
		run.Breaches = append(run.Breaches, startBreach(log[0]))
		open = 0
	}
	for i := 1; i < len(log); i++ {
		r := log[i]
		switch in := In(r, s); {
		case !in && open < 0:
			run.Breaches = append(run.Breaches, startBreach(r))
			open = len(run.Breaches) - 1
			run.Start, run.Counted = time.Time{}, 0
		case !in:
			b := &run.Breaches[open]
			b.Coldest, b.Warmest, b.Freshest = math.Min(b.Coldest, r.Temp), math.Max(b.Warmest, r.Temp),
				math.Min(b.Freshest, r.Salinity)
		case open >= 0:
			run.Breaches[open].To = r.At
			open = -1
			run.Start, run.Counted = r.At, 0
		default:
			dt := r.At.Sub(log[i-1].At)
			if dt > gap {
				run.Gaps = append(run.Gaps, Gap{log[i-1].At, r.At})
				continue
			}
			run.Counted += dt.Hours()
			if run.Counted >= hours-1e-9 {
				over := time.Duration((run.Counted - hours) * float64(time.Hour)).Round(time.Second)
				run.Ready, run.Counted = r.At.Add(-over), hours
				return run
			}
		}
	}
	return run
}

func startBreach(r Reading) Breach {
	return Breach{From: r.At, Coldest: r.Temp, Warmest: r.Temp, Freshest: r.Salinity}
}
