package stocking_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/stocking"
)

func find(t *testing.T, key string) species.Species {
	t.Helper()
	s, err := species.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMeshFor(t *testing.T) {
	for mm, want := range map[float64]float64{4: 2, 7.9: 2, 8: 4, 24.9: 6, 25: 9, 54: 14, 55: 20, 120: 20} {
		if m, ok := stocking.MeshFor(mm); !ok || m.Mm != want {
			t.Errorf("%v mm: %+v %v, want %v", mm, m, ok, want)
		}
	}
	if _, ok := stocking.MeshFor(3.9); ok {
		t.Error("3.9 mm in a bag")
	}
	// A mesh never holds a shell that can fall through it, and coarser meshes hold fewer.
	for i, m := range stocking.Meshes {
		if !(m.From > m.Mm) || (i > 0 && !(m.PerBag < stocking.Meshes[i-1].PerBag && m.Mm > stocking.Meshes[i-1].Mm)) {
			t.Errorf("mesh %+v", m)
		}
	}
}

func TestOysterPlan(t *testing.T) {
	p, err := stocking.For(find(t, "pacific"), 120000, 22, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Mesh.Mm != 6 || p.PerBag != 1200 || p.Bags != 100 || p.Trestles != 17 || p.Row != 51 {
		t.Errorf("%+v", p)
	}
	// One over a full bag takes a bag more; a farm's own count stands.
	p, _ = stocking.For(find(t, "pacific"), 120001, 22, 0)
	q, _ := stocking.For(find(t, "pacific"), 1000, 22, 250)
	if p.Bags != 101 || q.PerBag != 250 || q.Bags != 4 || q.Trestles != 1 {
		t.Errorf("%+v %+v", p, q)
	}
	if stocking.Ground(51) != 306 || stocking.Outgrows(p.Mesh) != 25 || !math.IsNaN(stocking.Outgrows(stocking.Meshes[5])) {
		t.Error("ground or outgrowing")
	}
}

func TestEveryMeshBagIsLiftable(t *testing.T) {
	for _, key := range []string{"pacific", "native", "eastern"} {
		s := find(t, key)
		for i, m := range stocking.Meshes {
			// A bag at the size it is graded up out of must not be too heavy to lift.
			top := s.Market * 1.2
			if i+1 < len(stocking.Meshes) {
				top = stocking.Meshes[i+1].From
			}
			if kg := float64(m.PerBag) * s.Weight(top) / 1000; kg > stocking.BagKg {
				t.Errorf("%s in %v mm mesh at %v mm: %v kg", key, m.Mm, top, kg)
			}
		}
	}
}

func TestMusselsAndClams(t *testing.T) {
	p, err := stocking.For(find(t, "mussel"), 90000, 12, 0)
	if err != nil || p.Rope != 150 || p.Bags != 0 {
		t.Errorf("%+v %v", p, err)
	}
	p, err = stocking.For(find(t, "manila"), 40000, 10, 0)
	if err != nil || p.Ground != 100 {
		t.Errorf("%+v %v", p, err)
	}
}

func TestForRefusals(t *testing.T) {
	p := find(t, "pacific")
	for _, c := range []struct {
		n      int
		mm     float64
		perBag int
		want   string
	}{
		{0, 20, 0, "1 to 100 million"},
		{10, 0, 0, "above 0"},
		{10, 200, 0, "under 160"},
		{10, 20, -1, "1 to 100000"},
		{10, 3, 0, "too small for a bag"},
	} {
		if _, err := stocking.For(p, c.n, c.mm, c.perBag); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}
