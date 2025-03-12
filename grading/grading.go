// Package grading reads the sheets a farm fills in as it grades shellfish, and sums them.
//
// A grading sheet is a CSV with a row for each lot counted: the date, the batch, the
// grade, the count and the kilograms. The grade is one the species sells by, or "under"
// for those put back to grow on, or "dead". Rows may come in any order and a batch may
// be graded over several days.
package grading

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/cultchworks/species"
)

// The grades that are not sizes.
const (
	Under = "under"
	Dead  = "dead"
)

// Lot is one row of a sheet.
type Lot struct {
	Day   time.Time
	Batch string
	Grade string
	Count int
	Kg    float64
	Line  int
}

// MaxLots is the most rows a sheet may hold.
const MaxLots = 200000

// Read reads a grading sheet.
func Read(r io.Reader) ([]Lot, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the grading sheet is empty")
	}
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		h = strings.ToLower(strings.TrimSpace(h))
		if _, seen := col[h]; !seen {
			col[h] = i
		}
	}
	for _, need := range []string{"date", "batch", "grade", "count", "kg"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("the grading sheet has no %s column", need)
		}
	}
	var lots []Lot
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		cell := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if strings.Join(rec, "") == "" {
			continue
		}
		if len(lots) == MaxLots {
			return nil, fmt.Errorf("the grading sheet has more than %d rows", MaxLots)
		}
		l := Lot{Batch: cell("batch"), Grade: strings.ToLower(cell("grade")), Line: line}
		if l.Day, err = time.Parse("2006-01-02", cell("date")); err != nil {
			return nil, fmt.Errorf("line %d: %q is not a date like 2025-03-14", line, cell("date"))
		}
		if l.Batch == "" || l.Grade == "" {
			return nil, fmt.Errorf("line %d: the batch and the grade must be given", line)
		}
		if l.Count, err = strconv.Atoi(cell("count")); err != nil || l.Count < 0 || l.Count > 10_000_000 {
			return nil, fmt.Errorf("line %d: %q is not a count", line, cell("count"))
		}
		if l.Kg, err = strconv.ParseFloat(cell("kg"), 64); err != nil || !(l.Kg >= 0) || l.Kg > 1e6 {
			return nil, fmt.Errorf("line %d: %q is not a weight in kg", line, cell("kg"))
		}
		if l.Count == 0 && l.Kg > 0 {
			return nil, fmt.Errorf("line %d: %v kg of nothing", line, l.Kg)
		}
		lots = append(lots, l)
	}
	if len(lots) == 0 {
		return nil, errors.New("the grading sheet has a heading but no rows")
	}
	return lots, nil
}

// Total is a grade's sum over a sheet.
type Total struct {
	Grade string
	Count int
	Kg    float64
}

// Mean is the mean weight of one animal, grams.
func (t Total) Mean() float64 {
	if t.Count == 0 {
		return 0
	}
	return t.Kg * 1000 / float64(t.Count)
}

// Sum totals the lots by grade: the species' grades heaviest first, then any other
// grade the sheet used by name, then under and dead.
func Sum(lots []Lot, s species.Species) []Total {
	by := map[string]*Total{}
	for _, l := range lots {
		t, ok := by[l.Grade]
		if !ok {
			t = &Total{Grade: l.Grade}
			by[l.Grade] = t
		}
		t.Count += l.Count
		t.Kg += l.Kg
	}
	rank := map[string]int{}
	for i, g := range s.Grades {
		rank[g.Name] = i
	}
	rank[Under], rank[Dead] = 1000, 1001
	var out []Total
	for _, t := range by {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		ri, iok := rank[out[i].Grade]
		rj, jok := rank[out[j].Grade]
		if !iok {
			ri = 500
		}
		if !jok {
			rj = 500
		}
		if ri != rj {
			return ri < rj
		}
		return out[i].Grade < out[j].Grade
	})
	return out
}

// Bounds is the lightest and heaviest a grade's animals should weigh, grams; the top
// grade has no heaviest. False for a grade the species does not sell by.
func Bounds(s species.Species, grade string) (lo, hi float64, ok bool) {
	for i, g := range s.Grades {
		if g.Name == grade {
			hi = -1
			if i > 0 {
				hi = s.Grades[i-1].Min
			}
			return g.Min, hi, true
		}
	}
	return 0, 0, false
}
