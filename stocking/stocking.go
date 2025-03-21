// Package stocking works out the gear a batch of shellfish takes at its size: oysters in
// mesh bags on trestles, mussels socked onto rope, and clams sown on the ground under net.
package stocking

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/cultchworks/species"
)

// Mesh is a bag of one mesh and the oysters it holds.
type Mesh struct {
	// Mm is the mesh opening, and From the smallest shell it holds, both mm.
	Mm, From float64
	// PerBag is the oysters a bag holds at that size.
	PerBag int
}

// Meshes run from the finest. An oyster goes in the coarsest bag it cannot fall through.
var Meshes = []Mesh{
	{Mm: 2, From: 4, PerBag: 5000},
	{Mm: 4, From: 8, PerBag: 2500},
	{Mm: 6, From: 15, PerBag: 1200},
	{Mm: 9, From: 25, PerBag: 600},
	{Mm: 14, From: 40, PerBag: 350},
	{Mm: 20, From: 55, PerBag: 110},
}

// Gear limits.
const (
	// BagKg is the most a full bag may weigh, kg: heavier, the trestle sags and the bag
	// is too heavy to turn.
	BagKg = 14.0
	// BagsPerTrestle is a three metre trestle's bags, in one row.
	BagsPerTrestle = 6
	// TrestleLength is a trestle's length along the row, m.
	TrestleLength = 3.0
	// RowSpacing is the distance between trestle rows, m, for a tractor between them.
	RowSpacing = 6.0
	// MusselPerMetre is the seed mussels socked onto a metre of rope.
	MusselPerMetre = 600
	// ClamPerM2 is the clam seed sown on a square metre under net.
	ClamPerM2 = 400
)

// MeshFor is the bag an oyster of a length goes in, and false for one too small for any.
func MeshFor(mm float64) (Mesh, bool) {
	for i := len(Meshes) - 1; i >= 0; i-- {
		if mm >= Meshes[i].From {
			return Meshes[i], true
		}
	}
	return Mesh{}, false
}

// Plan is the gear a batch takes.
type Plan struct {
	Count  int
	Length float64 // mm
	Kg     float64 // the batch's weight
	// For oysters: the mesh, the oysters a bag and the bags, the trestles and the length
	// of row they stand in, m.
	Mesh     Mesh
	PerBag   int
	Bags     int
	BagKg    float64
	Trestles int
	Row      float64
	// For mussels: the rope socked, m. For clams: the ground sown, m2.
	Rope, Ground float64
}

// For plans a batch of a count at a shell length, mm. A per bag of zero takes the mesh's
// own; another stands for the farm's.
func For(s species.Species, count int, mm float64, perBag int) (Plan, error) {
	if count < 1 || count > 100_000_000 {
		return Plan{}, errors.New("the batch must hold 1 to 100 million")
	}
	if !(mm > 0 && mm < s.LInf) {
		return Plan{}, fmt.Errorf("a %s is above 0 and under %v mm", s.Name, s.LInf)
	}
	if perBag < 0 || perBag > 100000 {
		return Plan{}, errors.New("a bag holds 1 to 100000")
	}
	p := Plan{Count: count, Length: mm, Kg: float64(count) * s.Weight(mm) / 1000}
	switch s.Group {
	case species.Oyster:
		m, ok := MeshFor(mm)
		if !ok {
			return Plan{}, fmt.Errorf("oysters under %v mm are too small for a bag; keep them in the nursery", Meshes[0].From)
		}
		p.Mesh, p.PerBag = m, m.PerBag
		if perBag > 0 {
			p.PerBag = perBag
		}
		p.Bags = (count + p.PerBag - 1) / p.PerBag
		p.BagKg = float64(p.PerBag) * s.Weight(mm) / 1000
		p.Trestles = (p.Bags + BagsPerTrestle - 1) / BagsPerTrestle
		p.Row = float64(p.Trestles) * TrestleLength
	case species.Mussel:
		p.Rope = float64(count) / MusselPerMetre
	default:
		p.Ground = float64(count) / ClamPerM2
	}
	return p, nil
}

// Ground is the foreshore a row of a length takes with its share of the spacing, m2.
func Ground(row float64) float64 { return row * RowSpacing }

// Outgrows is the length the oysters reach before they want the next mesh up, mm; NaN
// in the coarsest mesh.
func Outgrows(m Mesh) float64 {
	for i, x := range Meshes {
		if x.Mm == m.Mm && i+1 < len(Meshes) {
			return Meshes[i+1].From
		}
	}
	return math.NaN()
}
