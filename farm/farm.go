// Package farm reads a shellfish farm's record: its harvesting areas and every lot of
// stock put down in them, with what happened to each lot since. It is a JSON file in
// metric units throughout, kept by hand or written by the record command.
//
//	{
//	  "farm": "Saltings Oysters",
//	  "areas": [{"name": "Bay 3", "class": "A", "trestles": 120, "bags_per_trestle": 6}],
//	  "lots": [{"id": "B24-07", "species": "pacific", "area": "Bay 3", "placed": "2024-04-10",
//	            "count": 120000, "size_mm": 12,
//	            "events": [{"on": "2024-07-02", "kind": "grade", "count": 104000, "size_mm": 38},
//	                       {"on": "2025-02-03", "kind": "harvest", "count": 22000, "kg": 1650}]}]
//	}
//
// An event is a grade (the count kept and their size), a move (to another area), a loss
// (the count found dead) or a harvest (the count and weight taken out).
package farm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

// Area is a harvesting area in the record.
type Area struct {
	Name       string `json:"name"`
	Class      string `json:"class"`
	Trestles   int    `json:"trestles"`
	PerTrestle int    `json:"bags_per_trestle"`
}

// Bags is the bags the area's trestles hold.
func (a Area) Bags() int { return a.Trestles * a.PerTrestle }

// The kinds of event.
const (
	Grade   = "grade"
	Move    = "move"
	Loss    = "loss"
	Harvest = "harvest"
)

// Kinds lists the kinds of event.
var Kinds = []string{Grade, Move, Loss, Harvest}

// Event is something that happened to a lot.
type Event struct {
	On    string  `json:"on"`
	Kind  string  `json:"kind"`
	Count int     `json:"count,omitempty"`
	Size  float64 `json:"size_mm,omitempty"`
	Area  string  `json:"area,omitempty"`
	Kg    float64 `json:"kg,omitempty"`
}

// Day is the day of the event; the zero time if it cannot be read.
func (e Event) Day() time.Time { return day(e.On) }

// Lot is a lot of stock put down together.
type Lot struct {
	ID      string  `json:"id"`
	Species string  `json:"species"`
	Area    string  `json:"area"`
	Placed  string  `json:"placed"`
	Count   int     `json:"count"`
	Size    float64 `json:"size_mm"`
	Events  []Event `json:"events,omitempty"`
}

// PlacedOn is the day the lot went down; the zero time if it cannot be read.
func (l Lot) PlacedOn() time.Time { return day(l.Placed) }

// State is where a lot stands on a day.
type State struct {
	Area      string
	Alive     int
	Size      float64 // mm, at the last grade
	Sized     time.Time
	Harvested int
	Kg        float64
	Lost      int // found dead, and dropped at grading
}

// On is the lot's state at the end of a day, from the events up to it in the order the
// record gives them. A grade sets the count alive, so the gap between it and the count
// before counts as lost.
func (l Lot) On(t time.Time) State {
	s := State{Area: l.Area, Alive: l.Count, Size: l.Size, Sized: l.PlacedOn()}
	for _, e := range l.Events {
		if e.Day().After(t) {
			continue
		}
		switch e.Kind {
		case Grade:
			s.Lost += s.Alive - e.Count
			s.Alive, s.Size, s.Sized = e.Count, e.Size, e.Day()
		case Move:
			s.Area = e.Area
		case Loss:
			s.Alive -= e.Count
			s.Lost += e.Count
		case Harvest:
			s.Alive -= e.Count
			s.Harvested += e.Count
			s.Kg += e.Kg
		}
	}
	return s
}

// Survival is the share of the lot not lost: alive or harvested.
func (s State) Survival(placed int) float64 {
	if placed == 0 {
		return 0
	}
	return float64(s.Alive+s.Harvested) / float64(placed)
}

// Farm is a farm's record.
type Farm struct {
	Name  string `json:"farm"`
	Areas []Area `json:"areas"`
	Lots  []Lot  `json:"lots"`
}

// Area finds an area by name.
func (f Farm) Area(name string) (Area, bool) {
	for _, a := range f.Areas {
		if a.Name == name {
			return a, true
		}
	}
	return Area{}, false
}

// Lot finds a lot by id.
func (f Farm) Lot(id string) (Lot, bool) {
	for _, l := range f.Lots {
		if l.ID == id {
			return l, true
		}
	}
	return Lot{}, false
}

// DateLayout is how the record writes its days.
const DateLayout = "2006-01-02"

func day(s string) time.Time {
	t, _ := time.Parse(DateLayout, s)
	return t
}

// MaxBytes is the largest record read.
const MaxBytes = 8 << 20

// Read reads a farm record. A field the record does not know is refused, as it is most
// likely a misspelling of one it does, and so is anything after the record.
func Read(r io.Reader) (Farm, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Farm{}, err
	}
	if len(data) > MaxBytes {
		return Farm{}, fmt.Errorf("the record is larger than %d MB", MaxBytes>>20)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return Farm{}, errors.New("the record is empty")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var f Farm
	if err := dec.Decode(&f); err != nil {
		var syn *json.SyntaxError
		if errors.As(err, &syn) {
			line := bytes.Count(data[:syn.Offset], []byte("\n")) + 1
			return Farm{}, fmt.Errorf("line %d: %v", line, err)
		}
		return Farm{}, fmt.Errorf("not a farm record: %v", err)
	}
	if dec.More() {
		return Farm{}, errors.New("there is more after the record")
	}
	return f, nil
}
